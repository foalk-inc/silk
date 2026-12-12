package check

import (
	"strings"
	"unicode"

	"github.com/foalk-inc/udone/internal/baseline"

	"github.com/foalk-inc/udone/internal/tsgo/ast"
	"github.com/foalk-inc/udone/internal/tsgo/scanner"
)

// jsxStyleUses finds the uses of CSS in attr, a JSX attribute, when it is a
// style: style="display: grid" holds declarations, as an HTML page's style
// attribute does; style={{display: "grid"}} names properties, as React
// writes them, containerType, or as Solid does, "container-type", and gives
// each a value, whose keywords and functions in a string are uses too.
// name names file in the uses; text is file's text.
func jsxStyleUses(d *baseline.Data, name string, file *ast.SourceFile, text []byte, attr *ast.Node) []baseline.Use {
	if attr.Name() == nil || !ast.IsIdentifier(attr.Name()) || attr.Name().Text() != "style" {
		return nil
	}
	value := attr.Initializer()
	switch {
	case value == nil:
		return nil
	case ast.IsStringLiteral(value):
		start, end := stringContent(file, value)
		return d.DeclarationUses(name, text, start, end)
	case ast.IsJsxExpression(value) && value.Expression() != nil && ast.IsObjectLiteralExpression(value.Expression()):
	default:
		return nil
	}
	var uses []baseline.Use
	for _, property := range value.Expression().AsObjectLiteralExpression().Properties.Nodes {
		if !ast.IsPropertyAssignment(property) {
			continue
		}
		key := property.Name()
		var css string
		switch {
		case ast.IsIdentifier(key):
			css = kebab(key.Text())
		case ast.IsStringLiteral(key):
			css = strings.ToLower(key.Text())
		default:
			continue // computed: not known here
		}
		if strings.HasPrefix(css, "--") {
			continue // a custom property is no use
		}
		if s, ok := d.Lookup("css.properties." + css); ok {
			line, character := scanner.GetECMALineAndUTF16CharacterOfPosition(file, scanner.GetTokenPosOfNode(key, file, false))
			uses = append(uses, baseline.Use{File: name, Line: line + 1, Col: int(character) + 1, Status: s})
		}
		if v := property.Initializer(); v != nil && (ast.IsStringLiteral(v) || ast.IsNoSubstitutionTemplateLiteral(v)) {
			start, end := stringContent(file, v)
			uses = append(uses, d.ValueUses(name, text, start, end, css)...)
		}
	}
	return uses
}

// stringContent is where the text of a string literal, between its quotes,
// starts and ends in file.
func stringContent(file *ast.SourceFile, literal *ast.Node) (int, int) {
	start, end := scanner.GetTokenPosOfNode(literal, file, false)+1, literal.End()-1
	if end < start {
		return start, start
	}
	return start, end
}

// kebab is a property of CSS as CSS writes it, such as "container-type", for
// the name a style object gives it, such as "containerType".
func kebab(name string) string {
	var b strings.Builder
	for _, r := range name {
		if unicode.IsUpper(r) {
			b.WriteByte('-')
			r = unicode.ToLower(r)
		}
		b.WriteRune(r)
	}
	return b.String()
}
