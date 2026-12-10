package build

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestStrict(t *testing.T) {
	tests := map[string]struct {
		source string
		want   bool
	}{
		"directive":                  {source: `"use strict"; exports.a = 1;`, want: true},
		"single quotes":              {source: `'use strict'`, want: true},
		"after a license header":     {source: "/**\n * @license x\n */\n\"use strict\";", want: true},
		"after line comments":        {source: "// a\n// b\n\"use strict\";", want: true},
		"after a hashbang and a BOM": {source: "\xef\xbb\xbf#!/usr/bin/env node\n'use strict';", want: true},
		"none":                       {source: `exports.a = 1; "use strict";`, want: false},
		"empty":                      {source: ``, want: false},
		"unclosed comment":           {source: `/* "use strict"`, want: false},
	}
	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			assert.Equal(t, tt.want, strict([]byte(tt.source)))
		})
	}
}
