// Package scanner detects whether files are eligible for transformation.
package scanner

import (
	"go/ast"
	"strconv"
)

const tracingImportPath = "github.com/aws/smithy-go/tracing"

// ImportInfo describes the target tracing import found in a file.
type ImportInfo struct {
	Path  string
	Alias string
}

// DetectTracingImport returns import metadata for github.com/aws/smithy-go/tracing.
func DetectTracingImport(file *ast.File) (ImportInfo, bool) {
	for _, spec := range file.Imports {
		path, err := strconv.Unquote(spec.Path.Value)
		if err != nil {
			continue
		}
		if path != tracingImportPath {
			continue
		}

		alias := "tracing"
		if spec.Name != nil {
			alias = spec.Name.Name
		}

		return ImportInfo{
			Path:  path,
			Alias: alias,
		}, true
	}

	return ImportInfo{}, false
}
