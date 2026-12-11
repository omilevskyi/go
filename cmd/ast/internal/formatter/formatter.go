// Package formatter converts transformed AST back to formatted Go source.
package formatter

import (
	"bytes"
	"go/ast"
	"go/format"
	"go/token"
	"path"
	"regexp"
	"strconv"
	"strings"
)

// FormatAndFixImports renders an AST, applies gofmt formatting and import cleanup.
func FormatAndFixImports(filename string, fset *token.FileSet, file *ast.File) ([]byte, error) {
	removeUnusedImports(file)

	var buf bytes.Buffer
	if err := format.Node(&buf, fset, file); err != nil {
		return nil, err
	}

	return format.Source(buf.Bytes())
}

var (
	semverPathSegment    = regexp.MustCompile(`^v[0-9]+$`)
	gopkgInVersionSuffix = regexp.MustCompile(`^(.*)\.v[0-9]+$`)
)

func removeUnusedImports(file *ast.File) {
	usedPkgNames := map[string]struct{}{}
	ast.Inspect(file, func(n ast.Node) bool {
		sel, ok := n.(*ast.SelectorExpr)
		if !ok {
			return true
		}
		ident, ok := sel.X.(*ast.Ident)
		if !ok {
			return true
		}
		if ident.Obj != nil {
			return true
		}
		usedPkgNames[ident.Name] = struct{}{}
		return true
	})

	keptImports := make([]*ast.ImportSpec, 0, len(file.Imports))
	keptDecls := make([]ast.Decl, 0, len(file.Decls))
	for _, decl := range file.Decls {
		gen, ok := decl.(*ast.GenDecl)
		if !ok || gen.Tok != token.IMPORT {
			keptDecls = append(keptDecls, decl)
			continue
		}

		keptSpecs := make([]ast.Spec, 0, len(gen.Specs))
		for _, spec := range gen.Specs {
			imp, ok := spec.(*ast.ImportSpec)
			if !ok || shouldKeepImport(imp, usedPkgNames) {
				keptSpecs = append(keptSpecs, spec)
				if imp != nil {
					keptImports = append(keptImports, imp)
				}
			}
		}

		if len(keptSpecs) == 0 {
			continue
		}
		gen.Specs = keptSpecs
		keptDecls = append(keptDecls, gen)
	}

	file.Decls = keptDecls
	file.Imports = keptImports
}

func shouldKeepImport(spec *ast.ImportSpec, usedPkgNames map[string]struct{}) bool {
	if spec == nil {
		return true
	}
	if spec.Name != nil {
		if spec.Name.Name == "_" || spec.Name.Name == "." {
			return true
		}
		_, used := usedPkgNames[spec.Name.Name]
		return used
	}

	path, err := strconv.Unquote(spec.Path.Value)
	if err != nil {
		return true
	}
	for _, name := range importNameCandidates(path) {
		if _, used := usedPkgNames[name]; used {
			return true
		}
	}
	return false
}

func importNameCandidates(importPath string) []string {
	base := path.Base(importPath)
	candidates := []string{base}

	if strings.HasSuffix(base, "-go") {
		trimmed := strings.TrimSuffix(base, "-go")
		if trimmed != "" {
			candidates = append(candidates, trimmed)
		}
	}

	if strings.HasPrefix(base, "go-") {
		trimmed := strings.TrimPrefix(base, "go-")
		if trimmed != "" {
			candidates = append(candidates, trimmed)
		}
	}

	if match := gopkgInVersionSuffix.FindStringSubmatch(base); len(match) == 2 && match[1] != "" {
		candidates = append(candidates, match[1])
	}

	if semverPathSegment.MatchString(base) {
		trimmed := strings.TrimSuffix(importPath, "/"+base)
		parent := path.Base(trimmed)
		if parent != "." && parent != "/" && parent != "" {
			candidates = append(candidates, parent)
		}
	}

	seen := map[string]struct{}{}
	out := make([]string, 0, len(candidates))
	for _, c := range candidates {
		if c == "" {
			continue
		}
		if _, ok := seen[c]; ok {
			continue
		}
		seen[c] = struct{}{}
		out = append(out, c)
	}
	return out
}
