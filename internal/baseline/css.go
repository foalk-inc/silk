package baseline

import (
	"sort"
	"strings"

	"github.com/tdewolff/parse/v2"
	"github.com/tdewolff/parse/v2/css"
)

// CSSUses finds where a style sheet uses a feature of CSS that d knows, in
// order:
//
//   - a property, such as "css.properties.container-type", and a keyword of
//     its value, such as "css.properties.display.grid";
//   - an at-rule, such as "css.at-rules.container", and what its prelude
//     names, such as the media feature "css.at-rules.media.prefers-color-scheme",
//     or a descriptor in its block, such as "css.at-rules.font-face.font-display";
//   - a pseudo-class or pseudo-element, such as "css.selectors.has", and
//     nesting's "&", "css.selectors.nesting";
//   - a function, such as "css.types.color.color-mix".
//
// file names the sheet in the uses. A custom property is no use, though a
// function in its value is. With tailwind, the sheet is one Tailwind
// compiles: its at-rules, such as @apply and @theme, are Tailwind's, not
// CSS's, and are no use either, though what their blocks declare is.
func (d *Data) CSSUses(file string, sheet []byte, tailwind bool) []Use {
	p := cssParser{data: d, file: file, src: sheet, toks: tokenize(sheet), tailwind: tailwind}
	p.lines = lineStarts(sheet)
	p.block(true, "")
	return p.uses
}

type tokenKind int

const (
	tokIdent    tokenKind = iota
	tokFunction           // name(
	tokAtKeyword
	tokHash
	tokString
	tokURL
	tokNumber // a number, percentage or dimension
	tokDelim
	tokSpace
	tokColon
	tokSemicolon
	tokComma
	tokOpen  // ( or [
	tokClose // ) or ]
	tokLeftBrace
	tokRightBrace
)

type token struct {
	kind  tokenKind
	value string // an ident's, a function's or an at-keyword's name, in lower case; a delim's text
	pos   int    // byte offset of the token's start
}

// tokenize splits css into tokens with tdewolff/parse's lexer, which follows
// CSS Syntax Level 3, keeping what CSSUses reads: names, with their offsets.
func tokenize(sheet []byte) []token {
	var toks []token
	l := css.NewLexer(parse.NewInputBytes(sheet))
	for pos := 0; ; {
		tt, data := l.Next()
		if tt == css.ErrorToken {
			return toks // the end, or what cannot be read
		}
		t := token{kind: tokDelim, pos: pos}
		pos += len(data)
		switch tt {
		case css.CommentToken:
			continue
		case css.IdentToken, css.CustomPropertyNameToken:
			t.kind, t.value = tokIdent, strings.ToLower(string(data))
		case css.FunctionToken:
			t.kind, t.value = tokFunction, strings.ToLower(strings.TrimSuffix(string(data), "("))
		case css.AtKeywordToken:
			t.kind, t.value = tokAtKeyword, strings.ToLower(strings.TrimPrefix(string(data), "@"))
		case css.HashToken:
			t.kind = tokHash
		case css.StringToken, css.BadStringToken:
			t.kind = tokString
		case css.URLToken, css.BadURLToken:
			t.kind = tokURL
		case css.NumberToken, css.PercentageToken, css.DimensionToken, css.UnicodeRangeToken:
			t.kind = tokNumber
		case css.WhitespaceToken, css.CDOToken, css.CDCToken:
			t.kind = tokSpace
		case css.ColonToken:
			t.kind = tokColon
		case css.SemicolonToken:
			t.kind = tokSemicolon
		case css.CommaToken:
			t.kind = tokComma
		case css.LeftParenthesisToken, css.LeftBracketToken:
			t.kind = tokOpen
		case css.RightParenthesisToken, css.RightBracketToken:
			t.kind = tokClose
		case css.LeftBraceToken:
			t.kind = tokLeftBrace
		case css.RightBraceToken:
			t.kind = tokRightBrace
		default: // a delim, or a match such as ~=
			t.value = string(data)
		}
		toks = append(toks, t)
	}
}

type cssParser struct {
	data  *Data
	file  string
	src   []byte
	lines []int
	toks  []token
	i     int
	uses  []Use
	// tailwind is whether the sheet is Tailwind's to compile.
	tailwind bool
	// inStyle is whether what is read is in a style rule's block, where a
	// rule is nested, & or not.
	inStyle bool
}

// tailwindAtRules are Tailwind 4's own. CSS has an @apply of its own too, a
// proposal that no browser ships.
var tailwindAtRules = map[string]bool{
	"apply": true, "theme": true, "utility": true, "variant": true, "custom-variant": true,
	"source": true, "plugin": true, "config": true, "reference": true, "tailwind": true,
}

// conditional at-rules hold rules, as the sheet does; the block of another,
// such as @font-face, holds its own descriptors.
var conditional = map[string]bool{
	"media": true, "supports": true, "container": true, "layer": true, "scope": true,
	"starting-style": true, "document": true,
}

// block reads rules and declarations up to the end of the block, or of the
// sheet when top. In the block of a descriptor at-rule, such as @font-face,
// a declaration is a descriptor of at.
func (p *cssParser) block(top bool, at string) {
	for p.i < len(p.toks) {
		t := p.toks[p.i]
		switch t.kind {
		case tokSpace, tokSemicolon:
			p.i++
		case tokRightBrace:
			p.i++
			if !top {
				return
			}
		case tokAtKeyword:
			p.atRule()
		default:
			if top || p.ruleAhead() {
				p.rule()
			} else {
				p.declaration(at)
			}
		}
	}
}

// ruleAhead reports whether what starts here is a rule: a "{" comes before
// a ";" or "}", outside parentheses.
func (p *cssParser) ruleAhead() bool {
	depth := 0
	for _, t := range p.toks[p.i:] {
		switch {
		case t.kind == tokOpen || t.kind == tokFunction:
			depth++
		case t.kind == tokClose && depth > 0:
			depth--
		case depth > 0:
		case t.kind == tokLeftBrace:
			return true
		case t.kind == tokSemicolon || t.kind == tokRightBrace:
			return false
		}
	}
	return false
}

func (p *cssParser) atRule() {
	t := p.toks[p.i]
	name := t.value
	if p.tailwind && tailwindAtRules[name] {
		p.skipPrelude()
		return
	}
	p.use(t, "css.at-rules."+name)
	if name == "supports" {
		p.skipPrelude()
		return
	}
	p.i++
	for p.i < len(p.toks) {
		t := p.toks[p.i]
		switch t.kind {
		case tokSemicolon:
			p.i++
			return
		case tokRightBrace:
			return
		case tokLeftBrace:
			p.i++
			if conditional[name] {
				p.block(false, "")
				return
			}
			// What @keyframes or @font-face holds is not nested in a rule.
			inStyle := p.inStyle
			p.inStyle = false
			blockAt := name
			if name == "position-try" {
				blockAt = ""
			}
			p.block(false, blockAt)
			p.inStyle = inStyle
			return
		case tokIdent, tokFunction:
			if name != "container" || t.kind == tokFunction {
				p.use(t, "css.at-rules."+name+"."+t.value) // a media feature, layer, style() and so on
			}
			if t.kind == tokFunction {
				p.function(t)
			}
		}
		p.i++
	}
}

// skipPrelude passes over an at-rule's prelude, then reads its block, if any,
// as the sheet is read.
func (p *cssParser) skipPrelude() {
	for p.i++; p.i < len(p.toks); p.i++ {
		switch p.toks[p.i].kind {
		case tokSemicolon:
			p.i++
			return
		case tokRightBrace:
			return
		case tokLeftBrace:
			p.i++
			p.block(false, "")
			return
		}
	}
}

func (p *cssParser) rule() {
	nested := p.inStyle
	if nested {
		p.use(p.toks[p.i], "css.selectors.nesting")
	}
	for p.i < len(p.toks) {
		t := p.toks[p.i]
		switch t.kind {
		case tokLeftBrace:
			p.i++
			inStyle := p.inStyle
			p.inStyle = true
			p.block(false, "")
			p.inStyle = inStyle
			return
		case tokRightBrace:
			return
		case tokDelim:
			if t.value == "&" && !nested { // a nested rule is counted once, above
				p.use(t, "css.selectors.nesting")
			}
		case tokColon:
			next := p.i + 1
			if next < len(p.toks) && p.toks[next].kind == tokColon {
				next++
			}
			if next < len(p.toks) && (p.toks[next].kind == tokIdent || p.toks[next].kind == tokFunction) {
				p.use(t, "css.selectors."+p.toks[next].value)
				p.i = next
			}
		}
		p.i++
	}
}

func (p *cssParser) declaration(at string) {
	t := p.toks[p.i]
	if t.kind != tokIdent {
		p.skipDeclaration()
		return
	}
	if strings.HasPrefix(t.value, "--") {
		p.customProperty()
		return
	}
	property := t.value
	if at != "" {
		p.use(t, "css.at-rules."+at+"."+property)
	} else {
		p.use(t, "css.properties."+property)
	}
	p.i++
	for p.i < len(p.toks) {
		v := p.toks[p.i]
		switch v.kind {
		case tokSemicolon:
			p.i++
			return
		case tokRightBrace:
			return
		case tokIdent:
			if at == "" && v.value != "important" {
				p.use(v, "css.properties."+property+"."+v.value)
			}
		case tokFunction:
			p.function(v)
		}
		p.i++
	}
}

// customProperty reads a custom property's declaration, whose value is any
// tokens: only its functions are uses.
func (p *cssParser) customProperty() {
	start := p.i
	p.skipDeclaration()
	for _, t := range p.toks[start:p.i] {
		if t.kind == tokFunction {
			p.function(t)
		}
	}
}

func (p *cssParser) skipDeclaration() {
	depth := 0
	for ; p.i < len(p.toks); p.i++ {
		switch t := p.toks[p.i]; {
		case t.kind == tokOpen || t.kind == tokFunction || t.kind == tokLeftBrace && depth > 0:
			depth++
		case (t.kind == tokClose || t.kind == tokRightBrace) && depth > 0:
			depth--
		case depth > 0:
		case t.kind == tokSemicolon:
			p.i++
			return
		case t.kind == tokRightBrace:
			return
		}
	}
}

// function records a function of CSS, such as color-mix(), by the key that
// browser-compat-data puts it under among the types.
func (p *cssParser) function(t token) {
	if key, ok := p.data.cssFunctions[t.value]; ok {
		p.use(t, key)
	}
}

// use records a use of key at t, if d knows key.
func (p *cssParser) use(t token, key string) {
	s, ok := p.data.Lookup(key)
	if !ok {
		return
	}
	line, col := p.position(t.pos)
	p.uses = append(p.uses, Use{File: p.file, Line: line, Col: col, Status: s})
}

// position is the line and column of offset, from 1, the column in UTF-16
// units as editors count.
func (p *cssParser) position(offset int) (int, int) {
	line := sort.SearchInts(p.lines, offset+1) - 1 // the last start at or before offset
	col := 1
	for _, r := range string(p.src[p.lines[line]:offset]) {
		col++
		if r >= 0x10000 {
			col++
		}
	}
	return line + 1, col
}

func lineStarts(src []byte) []int {
	starts := []int{0}
	for i, c := range src {
		if c == '\n' {
			starts = append(starts, i+1)
		}
	}
	return starts
}
