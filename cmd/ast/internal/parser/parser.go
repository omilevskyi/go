// Package parser provides AST parsing helpers.
package parser

import (
	"go/ast"
	"go/parser"
	"go/token"
)

// ParseImports parses a file for imports only.
func ParseImports(path string) (*ast.File, *token.FileSet, error) {
	fset := token.NewFileSet()
	file, err := parser.ParseFile(fset, path, nil, parser.ImportsOnly)
	if err != nil {
		return nil, nil, err
	}
	return file, fset, nil
}

// ParseFile parses a full Go source file including comments.
func ParseFile(path string) (*ast.File, *token.FileSet, error) {
	fset := token.NewFileSet()
	file, err := parser.ParseFile(fset, path, nil, parser.ParseComments)
	if err != nil {
		return nil, nil, err
	}
	return file, fset, nil
}
