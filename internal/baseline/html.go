package baseline

import (
	"bytes"

	"github.com/tdewolff/parse/v2"
	"github.com/tdewolff/parse/v2/html"
)

// HTMLUses finds where a page, such as index.html, uses a feature of CSS
// that d knows, in order: in its <style> elements, as CSSUses reads a style
// sheet, and in its style attributes. file names the page in the uses.
func (d *Data) HTMLUses(file string, page []byte) []Use {
	lines := lineStarts(page)
	var uses []Use
	// A copy: the lexer writes into what it reads, as when it lowers the
	// case of an attribute's name.
	in := parse.NewInputBytes(bytes.Clone(page))
	l := html.NewLexer(in)
	inStyle := false
	for {
		tt, data := l.Next()
		end := in.Offset() // where the token just read ends in page
		switch tt {
		case html.ErrorToken:
			return uses // the end, or what cannot be read
		case html.StartTagToken:
			inStyle = bytes.EqualFold(l.Text(), []byte("style"))
		case html.EndTagToken:
			inStyle = false
		case html.TextToken:
			if inStyle {
				uses = append(uses, d.cssUses(file, page, lines, end-len(data), end, false, false)...)
			}
		case html.AttributeToken:
			if !bytes.EqualFold(l.AttrKey(), []byte("style")) {
				continue
			}
			value, start := l.AttrVal(), end-len(l.AttrVal())
			if n := len(value); n >= 2 && (value[0] == '"' || value[0] == '\'') && value[n-1] == value[0] {
				start, end = start+1, end-1
			}
			uses = append(uses, d.cssUses(file, page, lines, start, end, true, false)...)
		}
	}
}
