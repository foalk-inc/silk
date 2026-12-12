package printer

import (
	"github.com/foalk-inc/udone/internal/tsgo/ast"
	"github.com/foalk-inc/udone/internal/tsgo/tspath"
)

type SourceFileMetaDataProvider interface {
	GetSourceFileMetaData(path tspath.Path) *ast.SourceFileMetaData
}
