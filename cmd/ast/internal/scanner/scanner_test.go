package scanner

import (
	"go/parser"
	"go/token"
	"testing"
)

func TestDetectTracingImport(t *testing.T) {
	tests := []struct {
		name       string
		src        string
		wantAlias  string
		wantImport bool
	}{
		{
			name: "default alias",
			src: `package p
import "github.com/aws/smithy-go/tracing"
`,
			wantAlias:  "tracing",
			wantImport: true,
		},
		{
			name: "short alias",
			src: `package p
import tr "github.com/aws/smithy-go/tracing"
`,
			wantAlias:  "tr",
			wantImport: true,
		},
		{
			name: "custom alias",
			src: `package p
import smithytracing "github.com/aws/smithy-go/tracing"
`,
			wantAlias:  "smithytracing",
			wantImport: true,
		},
		{
			name: "no tracing import",
			src: `package p
import "fmt"
`,
			wantImport: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			fset := token.NewFileSet()
			file, err := parser.ParseFile(fset, "test.go", tt.src, parser.ImportsOnly)
			if err != nil {
				t.Fatalf("parse file: %v", err)
			}

			info, ok := DetectTracingImport(file)
			if ok != tt.wantImport {
				t.Fatalf("got import present=%v, want %v", ok, tt.wantImport)
			}
			if tt.wantImport && info.Alias != tt.wantAlias {
				t.Fatalf("got alias %q, want %q", info.Alias, tt.wantAlias)
			}
		})
	}
}
