package cli

import (
	"bytes"
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestAwsSmithyGoDirectoryFlagProcessesRelativePathsAndRestoresCWD(t *testing.T) {
	originalWD, err := os.Getwd()
	if err != nil {
		t.Fatalf("get current directory: %v", err)
	}
	t.Cleanup(func() {
		_ = os.Chdir(originalWD)
	})

	root := t.TempDir()
	workdir := filepath.Join(root, "work")
	if err := os.MkdirAll(workdir, 0o755); err != nil {
		t.Fatalf("create workdir: %v", err)
	}

	inputPath := filepath.Join(workdir, "sample.go")
	input := `package sample
import tr "github.com/aws/smithy-go/tracing"
func run(ctx any) {
	ctx, span := tr.StartSpan(ctx, "RetryLoop")
	defer span.End()
	span.End()
	_ = ctx
}
`
	if err := os.WriteFile(inputPath, []byte(input), 0o644); err != nil {
		t.Fatalf("write input: %v", err)
	}

	if err := os.Chdir(root); err != nil {
		t.Fatalf("change to test root: %v", err)
	}

	var stdout, stderr bytes.Buffer
	app := New("test", &stdout, &stderr)
	if err := app.Run(context.Background(), []string{
		"ast", "aws-smithy-go", "--directory", "work", "sample.go",
	}); err != nil {
		t.Fatalf("run command: %v", err)
	}

	currentWD, err := os.Getwd()
	if err != nil {
		t.Fatalf("get current directory: %v", err)
	}
	if currentWD != root {
		t.Fatalf("cwd mismatch: got %q want %q", currentWD, root)
	}

	output, err := os.ReadFile(inputPath)
	if err != nil {
		t.Fatalf("read output: %v", err)
	}
	result := string(output)
	if strings.Contains(result, "github.com/aws/smithy-go/tracing") {
		t.Fatalf("tracing import was not removed:\n%s", result)
	}
	if strings.Contains(result, "StartSpan") || strings.Contains(result, "span.End()") {
		t.Fatalf("tracing calls were not removed:\n%s", result)
	}
}

func TestAwsSmithyGoDirectoryFlagRestoresCWDOnError(t *testing.T) {
	originalWD, err := os.Getwd()
	if err != nil {
		t.Fatalf("get current directory: %v", err)
	}
	t.Cleanup(func() {
		_ = os.Chdir(originalWD)
	})

	root := t.TempDir()
	workdir := filepath.Join(root, "work")
	if err := os.MkdirAll(workdir, 0o755); err != nil {
		t.Fatalf("create workdir: %v", err)
	}

	if err := os.Chdir(root); err != nil {
		t.Fatalf("change to test root: %v", err)
	}

	var stdout, stderr bytes.Buffer
	app := New("test", &stdout, &stderr)
	err = app.Run(context.Background(), []string{
		"ast", "aws-smithy-go", "-C", "work", "missing.go",
	})
	if err == nil {
		t.Fatalf("expected command error for missing file")
	}

	currentWD, getErr := os.Getwd()
	if getErr != nil {
		t.Fatalf("get current directory: %v", getErr)
	}
	if currentWD != root {
		t.Fatalf("cwd mismatch after error: got %q want %q", currentWD, root)
	}
}

func TestAwsSmithyGoKeepOriginalWritesOrigFile(t *testing.T) {
	root := t.TempDir()
	path := filepath.Join(root, "sample.go")
	input := `package sample
import tr "github.com/aws/smithy-go/tracing"
func run(ctx any) {
	ctx, span := tr.StartSpan(ctx, "RetryLoop")
	defer span.End()
	return
}
`
	if err := os.WriteFile(path, []byte(input), 0o644); err != nil {
		t.Fatalf("write input: %v", err)
	}

	var stdout, stderr bytes.Buffer
	app := New("test", &stdout, &stderr)
	if err := app.Run(context.Background(), []string{
		"ast", "aws-smithy-go", "--keep-original", path,
	}); err != nil {
		t.Fatalf("run command: %v", err)
	}

	orig, err := os.ReadFile(path + ".orig")
	if err != nil {
		t.Fatalf("read .orig file: %v", err)
	}
	if string(orig) != input {
		t.Fatalf(".orig content mismatch\nwant:\n%s\ngot:\n%s", input, string(orig))
	}
}
