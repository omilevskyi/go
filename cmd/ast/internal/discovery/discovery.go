// Package discovery finds Go files to process from CLI path inputs.
package discovery

import (
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
)

const (
	sfxGo     = ".go"
	sfxTestGo = "_test.go"
)

// Discover resolves CLI inputs into deterministic Go file paths.
func Discover(inputs []string) ([]string, []error) {
	collected := map[string]struct{}{}
	var errs []error

	for _, input := range inputs {
		switch {
		case strings.HasSuffix(input, "/..."):
			root := strings.TrimSuffix(input, "/...")
			if root == "" {
				root = "."
			}
			if err := collectRecursive(root, collected, false); err != nil {
				errs = append(errs, fmt.Errorf("discover %q: %w", input, err))
			}
		case hasGlobMeta(input):
			matches, err := filepath.Glob(input)
			if err != nil {
				errs = append(errs, fmt.Errorf("glob %q: %w", input, err))
				continue
			}
			if len(matches) == 0 {
				errs = append(errs, fmt.Errorf("glob %q: no matches", input))
				continue
			}
			for _, match := range matches {
				if err := collectPath(match, collected, false); err != nil {
					errs = append(errs, fmt.Errorf("discover %q: %w", match, err))
				}
			}
		default:
			if err := collectPath(input, collected, true); err != nil {
				errs = append(errs, fmt.Errorf("discover %q: %w", input, err))
			}
		}
	}

	files := make([]string, 0, len(collected))
	for file := range collected {
		files = append(files, file)
	}
	sort.Strings(files)
	return files, errs
}

func collectPath(path string, out map[string]struct{}, allowExplicitTest bool) error {
	info, err := os.Stat(path)
	if err != nil {
		return err
	}

	if info.IsDir() {
		return collectRecursive(path, out, false)
	}

	if !strings.HasSuffix(path, sfxGo) {
		return fmt.Errorf("not a Go source file")
	}

	if strings.HasSuffix(path, sfxTestGo) && !allowExplicitTest {
		return nil
	}

	out[filepath.Clean(path)] = struct{}{}
	return nil
}

func collectRecursive(root string, out map[string]struct{}, allowExplicitTest bool) error {
	visited := map[string]struct{}{}
	return walkRecursive(root, out, allowExplicitTest, visited)
}

func walkRecursive(path string, out map[string]struct{}, allowExplicitTest bool, visited map[string]struct{}) error {
	info, err := os.Stat(path)
	if err != nil {
		return err
	}

	if !info.IsDir() {
		if !strings.HasSuffix(path, sfxGo) {
			return nil
		}
		if strings.HasSuffix(path, sfxTestGo) && !allowExplicitTest {
			return nil
		}
		out[filepath.Clean(path)] = struct{}{}
		return nil
	}

	realPath, err := filepath.EvalSymlinks(path)
	if err != nil {
		return err
	}
	realPath = filepath.Clean(realPath)
	if _, ok := visited[realPath]; ok {
		return nil
	}
	visited[realPath] = struct{}{}

	entries, err := os.ReadDir(path)
	if err != nil {
		return err
	}

	for _, entry := range entries {
		child := filepath.Join(path, entry.Name())
		if err := walkRecursive(child, out, allowExplicitTest, visited); err != nil {
			return err
		}
	}

	return nil
}

func hasGlobMeta(s string) bool {
	return strings.ContainsAny(s, "*?[")
}
