package baseline_test

import (
	"fmt"
	"testing"

	"github.com/foalk-inc/udone/internal/baseline"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestHTMLUses(t *testing.T) {
	tests := map[string]struct {
		page string
		want []string // "line:col key"
	}{
		"a <style> element, as a style sheet": {
			page: "<!doctype html>\n<style>\n  .a:has(img) { display: grid }\n</style>",
			want: []string{"3:5 css.selectors.has", "3:17 css.properties.display", "3:26 css.properties.display.grid"},
		},
		"a style attribute, as declarations": {
			page: `<div class="a" style="display: grid; color: color-mix(in oklch, red, blue)"></div>`,
			want: []string{"1:23 css.properties.display", "1:32 css.properties.display.grid", "1:38 css.properties.color", "1:45 css.types.color.color-mix"},
		},
		"a style attribute in single quotes, in any case": {
			page: `<p STYLE='opacity: 1'>`,
			want: []string{"1:11 css.properties.opacity"},
		},
		"a style attribute unquoted": {
			page: `<p style=opacity:1>`,
			want: []string{"1:10 css.properties.opacity"},
		},
		"each <style>, and the text between them is no style": {
			page: "<style>.a { opacity: 0 }</style>\n<p>display: grid</p>\n<style>.b { opacity: 1 }</style>",
			want: []string{"1:13 css.properties.opacity", "3:13 css.properties.opacity"},
		},
		"other attributes and comments are no style": {
			page: `<!-- <style>.a { opacity: 0 }</style> --><p title="display: grid" data-style="opacity: 1">`,
			want: nil,
		},
		"a script is no style": {
			page: `<script>const css = "<style>.a { opacity: 0 }</style>";</script>`,
			want: nil,
		},
	}
	d, err := baseline.Parse([]byte(cssData))
	require.NoError(t, err)
	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			page := []byte(tt.page)

			got := d.HTMLUses("index.html", page)

			assert.Equal(t, tt.page, string(page), "the page is left as it was")
			var uses []string
			for _, u := range got {
				assert.Equal(t, "index.html", u.File)
				uses = append(uses, fmt.Sprintf("%d:%d %s", u.Line, u.Col, u.Key))
			}
			assert.Equal(t, tt.want, uses)
		})
	}
}

func TestHTMLUses_LeavesThePageAsItWas(t *testing.T) {
	d, err := baseline.Parse([]byte(cssData))
	require.NoError(t, err)
	page := make([]byte, 0, 64) // room past its end, where a lexer may write
	page = append(page, "<style>.a { opacity: 0 }</style><style>.b{}</style>"...)
	spare := page[:cap(page)]
	spare[len(page)] = 'x'

	d.HTMLUses("index.html", page)

	assert.Equal(t, "<style>.a { opacity: 0 }</style><style>.b{}</style>", string(page))
	assert.Equal(t, byte('x'), spare[len(page)], "nor what follows it")
}
