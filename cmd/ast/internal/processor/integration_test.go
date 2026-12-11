package processor

import (
	"go/parser"
	"go/token"
	"os"
	"path/filepath"
	"strings"
	"testing"

	awssmithygo "github.com/omilevskyi/go/ast/internal/transformers/aws_smithy_go"
)

func TestProcessTransformsAndFormatsFile(t *testing.T) {
	root := t.TempDir()
	path := filepath.Join(root, "sample.go")
	input := `package sample
import (
	"context"
	"fmt"
	tr "github.com/aws/smithy-go/tracing"
)
func run(ctx context.Context) context.Context {
	ctx, span := tr.StartSpan(ctx, "RetryLoop")
	defer span.End()
	fmt.Println("ok")
	span.End()
	return ctx
}
`
	if err := os.WriteFile(path, []byte(input), 0o644); err != nil {
		t.Fatalf("write input: %v", err)
	}

	p := New(awssmithygo.New())
	stats, err := p.Process([]string{path})
	if err != nil {
		t.Fatalf("process failed: %v", err)
	}

	if stats.Scanned != 1 || stats.Modified != 1 || stats.Errors != 0 {
		t.Fatalf("unexpected stats: %+v", stats)
	}

	out, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("read output: %v", err)
	}
	output := string(out)
	if strings.Contains(output, "StartSpan") || strings.Contains(output, "span.End()") {
		t.Fatalf("tracing statements remain in output:\n%s", output)
	}
	if strings.Contains(output, "github.com/aws/smithy-go/tracing") {
		t.Fatalf("tracing import remains in output:\n%s", output)
	}

	fset := token.NewFileSet()
	if _, err := parser.ParseFile(fset, path, out, parser.ParseComments); err != nil {
		t.Fatalf("output is not valid Go code: %v", err)
	}
}

func TestProcessRemovesComplexTracingShapes(t *testing.T) {
	root := t.TempDir()
	path := filepath.Join(root, "sample.go")
	input := `package sample
import (
	"context"
	"fmt"
	tr "github.com/aws/smithy-go/tracing"
)
type Options struct {
	TracerProvider tr.TracerProvider
}
func operationTracer(p tr.TracerProvider) tr.Tracer { return nil }
func resolveTracerProvider(options *Options) {
	if options.TracerProvider == nil {
		options.TracerProvider = &tr.NopTracerProvider{}
	}
}
func run(ctx context.Context, options *Options) context.Context {
	tracer := operationTracer(options.TracerProvider)
	spanName := fmt.Sprintf("%s.%s", "svc", "op")
	ctx = tr.WithOperationTracer(ctx, tracer)
	ctx, span := tracer.StartSpan(ctx, spanName)
	defer span.End()
	span.SetStatus(tr.SpanStatusOK)
	return ctx
}
`
	if err := os.WriteFile(path, []byte(input), 0o644); err != nil {
		t.Fatalf("write input: %v", err)
	}

	p := New(awssmithygo.New())
	stats, err := p.Process([]string{path})
	if err != nil {
		t.Fatalf("process failed: %v", err)
	}

	if stats.Scanned != 1 || stats.Modified != 1 || stats.Errors != 0 {
		t.Fatalf("unexpected stats: %+v", stats)
	}

	out, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("read output: %v", err)
	}
	output := string(out)
	for _, needle := range []string{
		"github.com/aws/smithy-go/tracing",
		"operationTracer(",
		"WithOperationTracer",
		"StartSpan(",
		"span.End()",
		"SetStatus(",
		"NopTracerProvider",
	} {
		if strings.Contains(output, needle) {
			t.Fatalf("unexpected %q in output:\n%s", needle, output)
		}
	}
	if !strings.Contains(output, "TracerProvider any") {
		t.Fatalf("TracerProvider type was not rewritten:\n%s", output)
	}
	if !strings.Contains(output, "options.TracerProvider = struct") {
		t.Fatalf("NopTracerProvider assignment was not rewritten:\n%s", output)
	}
}

func TestProcessRewritesStreamLengthBindingWithoutTracingImport(t *testing.T) {
	root := t.TempDir()
	path := filepath.Join(root, "client.go")
	input := `package http
func f(req any) {
	length, ok, err := req.StreamLength()
	if err != nil {
		return
	}
	if ok {
	}
}
`
	if err := os.WriteFile(path, []byte(input), 0o644); err != nil {
		t.Fatalf("write input: %v", err)
	}

	p := New(awssmithygo.New())
	stats, err := p.Process([]string{path})
	if err != nil {
		t.Fatalf("process failed: %v", err)
	}

	if stats.Scanned != 1 || stats.Modified != 1 || stats.Errors != 0 {
		t.Fatalf("unexpected stats: %+v", stats)
	}

	out, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("read output: %v", err)
	}
	output := string(out)
	if !strings.Contains(output, "_, ok, err := req.StreamLength()") {
		t.Fatalf("StreamLength binding was not rewritten:\n%s", output)
	}
}

func TestProcessPreservesInnerCtxFromStartSpan(t *testing.T) {
	root := t.TempDir()
	path := filepath.Join(root, "auth.go")
	input := `package sample
import (
	"context"
	tr "github.com/aws/smithy-go/tracing"
)
func run(ctx context.Context) context.Context {
	innerCtx, span := tr.StartSpan(ctx, "op")
	defer span.End()
	return innerCtx
}
`
	if err := os.WriteFile(path, []byte(input), 0o644); err != nil {
		t.Fatalf("write input: %v", err)
	}

	p := New(awssmithygo.New())
	stats, err := p.Process([]string{path})
	if err != nil {
		t.Fatalf("process failed: %v", err)
	}
	if stats.Scanned != 1 || stats.Modified != 1 || stats.Errors != 0 {
		t.Fatalf("unexpected stats: %+v", stats)
	}

	out, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("read output: %v", err)
	}
	output := string(out)
	if strings.Contains(output, "StartSpan(") || strings.Contains(output, "span.End()") {
		t.Fatalf("tracing code remains in output:\n%s", output)
	}
	if !strings.Contains(output, "innerCtx := ctx") {
		t.Fatalf("innerCtx was not preserved correctly:\n%s", output)
	}
}
