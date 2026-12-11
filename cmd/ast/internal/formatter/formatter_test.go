package formatter

import (
	"go/parser"
	"go/token"
	"strings"
	"testing"
)

func TestFormatAndFixImportsRemovesUnusedImports(t *testing.T) {
	const src = `package p
import (
	"fmt"
	"context"
	tr "github.com/aws/smithy-go/tracing"
)
func f(ctx context.Context) {
	_ = ctx
}
`

	fset := token.NewFileSet()
	file, err := parser.ParseFile(fset, "input.go", src, parser.ParseComments)
	if err != nil {
		t.Fatalf("parse input: %v", err)
	}

	out, err := FormatAndFixImports("input.go", fset, file)
	if err != nil {
		t.Fatalf("format: %v", err)
	}

	got := string(out)
	if strings.Contains(got, `"fmt"`) {
		t.Fatalf("fmt import was not removed:\n%s", got)
	}
	if strings.Contains(got, `"github.com/aws/smithy-go/tracing"`) {
		t.Fatalf("tracing import was not removed:\n%s", got)
	}
	if !strings.Contains(got, `"context"`) {
		t.Fatalf("context import should stay:\n%s", got)
	}
}

func TestFormatAndFixImportsKeepsSemverPathImportWhenUsed(t *testing.T) {
	const src = `package p
import "math/rand/v2"
func f() int {
	return rand.Int()
}
`

	fset := token.NewFileSet()
	file, err := parser.ParseFile(fset, "input.go", src, parser.ParseComments)
	if err != nil {
		t.Fatalf("parse input: %v", err)
	}

	out, err := FormatAndFixImports("input.go", fset, file)
	if err != nil {
		t.Fatalf("format: %v", err)
	}

	got := string(out)
	if !strings.Contains(got, `"math/rand/v2"`) {
		t.Fatalf("semver-path import was incorrectly removed:\n%s", got)
	}
}

func TestFormatAndFixImportsKeepsDashGoPathImportWhenUsed(t *testing.T) {
	const src = `package p
import "github.com/aws/smithy-go"
func f() smithy.Properties {
	return smithy.Properties{}
}
`

	fset := token.NewFileSet()
	file, err := parser.ParseFile(fset, "input.go", src, parser.ParseComments)
	if err != nil {
		t.Fatalf("parse input: %v", err)
	}

	out, err := FormatAndFixImports("input.go", fset, file)
	if err != nil {
		t.Fatalf("format: %v", err)
	}

	got := string(out)
	if !strings.Contains(got, `"github.com/aws/smithy-go"`) {
		t.Fatalf("smithy-go import was incorrectly removed:\n%s", got)
	}
}
