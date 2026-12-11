package discovery

import (
	"os"
	"path/filepath"
	"testing"
)

func TestDiscoverRecursiveExcludesTests(t *testing.T) {
	root := t.TempDir()
	mustWriteFile(t, filepath.Join(root, "a.go"), "package p\n")
	mustWriteFile(t, filepath.Join(root, "a_test.go"), "package p\n")
	mustWriteFile(t, filepath.Join(root, "sub", "b.go"), "package p\n")
	mustWriteFile(t, filepath.Join(root, "sub", "b_test.go"), "package p\n")

	files, errs := Discover([]string{filepath.Join(root, "...")})
	if len(errs) != 0 {
		t.Fatalf("unexpected errors: %v", errs)
	}

	if len(files) != 2 {
		t.Fatalf("got %d files, want 2; files=%v", len(files), files)
	}

	for _, file := range files {
		if filepath.Ext(file) != ".go" {
			t.Fatalf("unexpected non-go file: %q", file)
		}
		if hasTestSuffix(file) {
			t.Fatalf("unexpected test file included: %q", file)
		}
	}
}

func TestDiscoverExplicitTestFileIncluded(t *testing.T) {
	root := t.TempDir()
	testFile := filepath.Join(root, "explicit_test.go")
	mustWriteFile(t, testFile, "package p\n")

	files, errs := Discover([]string{testFile})
	if len(errs) != 0 {
		t.Fatalf("unexpected errors: %v", errs)
	}
	if len(files) != 1 || files[0] != testFile {
		t.Fatalf("got files=%v, want [%q]", files, testFile)
	}
}

func TestDiscoverRecursiveFollowsSymlinkedDirectories(t *testing.T) {
	root := t.TempDir()
	targetDir := filepath.Join(root, "real", "service", "sts")
	mustWriteFile(t, filepath.Join(targetDir, "auth.go"), "package p\n")
	mustWriteFile(t, filepath.Join(root, "main.go"), "package p\n")

	linkParent := filepath.Join(root, "vendor", "github.com", "aws")
	if err := os.MkdirAll(linkParent, 0o755); err != nil {
		t.Fatalf("mkdir: %v", err)
	}
	linkPath := filepath.Join(linkParent, "aws-sdk-go-v2")
	if err := os.Symlink(filepath.Join(root, "real"), linkPath); err != nil {
		t.Fatalf("symlink: %v", err)
	}

	files, errs := Discover([]string{filepath.Join(linkParent, "...")})
	if len(errs) != 0 {
		t.Fatalf("unexpected errors: %v", errs)
	}

	want := filepath.Clean(filepath.Join(linkPath, "service", "sts", "auth.go"))
	found := false
	for _, file := range files {
		if filepath.Clean(file) == want {
			found = true
			break
		}
	}
	if !found {
		t.Fatalf("symlinked Go file not discovered, want %q in %v", want, files)
	}
}

func mustWriteFile(t *testing.T, path, content string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatalf("mkdir: %v", err)
	}
	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		t.Fatalf("write file: %v", err)
	}
}

func hasTestSuffix(path string) bool {
	return len(path) >= len("_test.go") && path[len(path)-len("_test.go"):] == "_test.go"
}
