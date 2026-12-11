package sourcemap

import "github.com/foalk-inc/udone/internal/tsgo/core"

type Source interface {
	Text() string
	FileName() string
	ECMALineMap() []core.TextPos
}
