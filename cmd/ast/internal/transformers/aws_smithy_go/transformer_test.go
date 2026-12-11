package awssmithygo

import (
	"go/format"
	"go/parser"
	"go/token"
	"strings"
	"testing"

	"github.com/omilevskyi/go/ast/internal/transformer"
)

func TestTransformRemovesStartSpanAndDefer(t *testing.T) {
	input := `package p
import tr "github.com/aws/smithy-go/tracing"
func f(ctx any) {
	ctx, span := tr.StartSpan(ctx, "RetryLoop")
	defer span.End()
	_ = ctx
}
`

	out := transformSource(t, input, "tr")
	if strings.Contains(out, "StartSpan") {
		t.Fatalf("StartSpan assignment still present:\n%s", out)
	}
	if strings.Contains(out, "defer span.End()") {
		t.Fatalf("defer span.End still present:\n%s", out)
	}
}

func TestTransformRemovesSpanEndCall(t *testing.T) {
	input := `package p
import "github.com/aws/smithy-go/tracing"
func f() {
	span.End()
}
`

	out := transformSource(t, input, "tracing")
	if strings.Contains(out, "span.End()") {
		t.Fatalf("span.End call still present:\n%s", out)
	}
}

func TestTransformRemovesDeferSpanEnd(t *testing.T) {
	input := `package p
import "github.com/aws/smithy-go/tracing"
func f() {
	defer span.End()
}
`

	out := transformSource(t, input, "tracing")
	if strings.Contains(out, "defer span.End()") {
		t.Fatalf("defer span.End call still present:\n%s", out)
	}
}

func TestTransformRemovesGetSpanAndSetProperty(t *testing.T) {
	input := `package p
import tr "github.com/aws/smithy-go/tracing"
func f(ctx any) {
	span, _ := tr.GetSpan(ctx)
	span.SetProperty("k", "v")
}
`

	out := transformSource(t, input, "tr")
	if strings.Contains(out, "GetSpan") {
		t.Fatalf("GetSpan assignment still present:\n%s", out)
	}
	if strings.Contains(out, "SetProperty") {
		t.Fatalf("SetProperty call still present:\n%s", out)
	}
}

func TestTransformRemovesTracerStartSpanStatusAndSupportAssignments(t *testing.T) {
	input := `package p
import (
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
func f(ctx any) {
	tracer := operationTracer(nil)
	spanName := fmt.Sprintf("%s.%s", "svc", "op")
	ctx = tr.WithOperationTracer(ctx, tracer)
	ctx, span := tracer.StartSpan(ctx, spanName)
	defer span.End()
	span.SetStatus(tr.SpanStatusOK)
	_, span = tr.PopSpan(ctx)
	span.End()
}
`

	out := transformSource(t, input, "tr")
	for _, needle := range []string{
		"tracer :=",
		"spanName :=",
		"operationTracer(",
		"WithOperationTracer",
		"StartSpan(",
		"defer span.End()",
		"SetStatus(",
		"PopSpan(",
		"span.End()",
		"NopTracerProvider",
	} {
		if strings.Contains(out, needle) {
			t.Fatalf("unexpected %q in output:\n%s", needle, out)
		}
	}
	if !strings.Contains(out, "TracerProvider any") {
		t.Fatalf("expected TracerProvider type to be rewritten:\n%s", out)
	}
	if !strings.Contains(out, "options.TracerProvider = struct") {
		t.Fatalf("expected NopTracerProvider assignment rewrite:\n%s", out)
	}
}

func TestTransformRewritesUnusedStreamLengthBinding(t *testing.T) {
	input := `package p
import tr "github.com/aws/smithy-go/tracing"
func f(req any) {
	length, ok, err := req.StreamLength()
	if err != nil {
		return
	}
	if ok {
		span.SetProperty("http.response_content_length", length)
	}
}
`

	out := transformSource(t, input, "tr")
	if strings.Contains(out, "span.SetProperty(") {
		t.Fatalf("SetProperty call still present:\n%s", out)
	}
	if !strings.Contains(out, "_, ok, err := req.StreamLength()") {
		t.Fatalf("expected StreamLength first binding to be rewritten:\n%s", out)
	}
}

func TestTransformRewritesStreamLengthDefineToAssignWhenNoNewBindingsRemain(t *testing.T) {
	input := `package p
import tr "github.com/aws/smithy-go/tracing"
func f(req any) {
	ok := true
	err := error(nil)
	_, _ = ok, err
	length, ok, err := req.StreamLength()
	if err != nil {
		return
	}
	if ok {
		span.SetProperty("http.response_content_length", length)
	}
}
`

	out := transformSource(t, input, "tr")
	if strings.Contains(out, "span.SetProperty(") {
		t.Fatalf("SetProperty call still present:\n%s", out)
	}
	if !strings.Contains(out, "_, ok, err = req.StreamLength()") {
		t.Fatalf("expected StreamLength binding to switch to assignment:\n%s", out)
	}
}

func TestTransformRewritesUnusedHostPortBindings(t *testing.T) {
	input := `package p
import tr "github.com/aws/smithy-go/tracing"
func f(req any) {
	host, port, err := req.GetHostPort()
	if err != nil {
		return
	}
	span.SetProperty("net.peer.name", host)
	span.SetProperty("net.peer.port", port)
}
`

	out := transformSource(t, input, "tr")
	if strings.Contains(out, "SetProperty(") {
		t.Fatalf("SetProperty call still present:\n%s", out)
	}
	if !strings.Contains(out, "_, _, err := req.GetHostPort()") {
		t.Fatalf("expected host/port bindings to be rewritten:\n%s", out)
	}
}

func TestTransformDoesNotRewriteRegularAssignments(t *testing.T) {
	input := `package p
import tr "github.com/aws/smithy-go/tracing"
func f() {
	var x any
	x = nil
	span.SetProperty("k", "v")
	_ = x
}
`

	out := transformSource(t, input, "tr")
	if strings.Contains(out, "_ = nil") {
		t.Fatalf("regular assignment was incorrectly rewritten:\n%s", out)
	}
	if !strings.Contains(out, "x = nil") {
		t.Fatalf("expected regular assignment to remain unchanged:\n%s", out)
	}
}

func TestTransformPreservesInnerContextFromStartSpan(t *testing.T) {
	input := `package p
import tr "github.com/aws/smithy-go/tracing"
func f(ctx any) {
	innerCtx, span := tr.StartSpan(ctx, "op")
	defer span.End()
	_ = innerCtx
}
`

	out := transformSource(t, input, "tr")
	if strings.Contains(out, "StartSpan(") {
		t.Fatalf("StartSpan call should be removed:\n%s", out)
	}
	if strings.Contains(out, "span.End()") {
		t.Fatalf("span.End should be removed:\n%s", out)
	}
	if !strings.Contains(out, "innerCtx := ctx") {
		t.Fatalf("expected innerCtx to be preserved:\n%s", out)
	}
}

func transformSource(t *testing.T, src, alias string) string {
	t.Helper()
	fset := token.NewFileSet()
	file, err := parser.ParseFile(fset, "input.go", src, parser.ParseComments)
	if err != nil {
		t.Fatalf("parse input: %v", err)
	}

	tr := New()
	changed, err := tr.Transform(file, fset, transformer.Context{TracingAlias: alias})
	if err != nil {
		t.Fatalf("transform: %v", err)
	}
	if !changed {
		t.Fatalf("expected file to be changed")
	}

	b, err := format.Source(mustPrintFile(t, fset, file))
	if err != nil {
		t.Fatalf("format source: %v", err)
	}
	return string(b)
}

func mustPrintFile(t *testing.T, fset *token.FileSet, file any) []byte {
	t.Helper()
	var sb strings.Builder
	if err := format.Node(&sb, fset, file); err != nil {
		t.Fatalf("print file: %v", err)
	}
	return []byte(sb.String())
}
