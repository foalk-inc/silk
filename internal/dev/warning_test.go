package dev

import (
	"testing"

	"github.com/foalk-inc/udone/internal/importmap"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestMapping_Head_Slow(t *testing.T) {
	m := &mapping{made: importmap.Record{Map: importmap.Map{
		Slow: []importmap.Slow{{Specifier: "icons", Files: 121, App: "src/</script>.tsx"}},
	}}}

	got, err := m.head("/@udone/npm/", "/@udone/")

	require.NoError(t, err)
	assert.Contains(t, got, `<script>console.warn("udone: slow import: src/`)
	assert.Contains(t, got, "uses icons as a whole")
	assert.NotContains(t, got, "src/</script>", "a file name cannot end the script")
}
