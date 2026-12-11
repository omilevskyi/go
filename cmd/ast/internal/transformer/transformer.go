// Package transformer defines extension points for AST rewrites.
package transformer

import (
	"go/ast"
	"go/token"
)

// Context carries per-file metadata needed by transformers.
type Context struct {
	TracingAlias string
}

// Transformer rewrites an AST file and reports whether it changed.
type Transformer interface {
	Name() string
	Transform(file *ast.File, fset *token.FileSet, ctx Context) (changed bool, err error)
}
