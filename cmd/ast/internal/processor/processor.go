// Package processor orchestrates discovery, parsing, transformation and rewrites.
package processor

import (
	"bytes"
	"fmt"
	"os"

	"github.com/omilevskyi/go/ast/internal/discovery"
	"github.com/omilevskyi/go/ast/internal/formatter"
	"github.com/omilevskyi/go/ast/internal/parser"
	"github.com/omilevskyi/go/ast/internal/reporting"
	"github.com/omilevskyi/go/ast/internal/scanner"
	"github.com/omilevskyi/go/ast/internal/transformer"
)

// Processor executes the source refactoring pipeline.
type Processor struct {
	transformers []transformer.Transformer
}

// ProcessOptions configures file rewrite behavior.
type ProcessOptions struct {
	KeepOriginal bool
}

// New creates a processor using the provided AST transformers.
func New(transformers ...transformer.Transformer) *Processor {
	return &Processor{transformers: transformers}
}

// Process applies transformer rules to files resolved from input paths.
func (p *Processor) Process(paths []string) (reporting.Stats, error) {
	return p.ProcessWithOptions(paths, ProcessOptions{})
}

// ProcessWithOptions applies transformer rules with explicit processing options.
func (p *Processor) ProcessWithOptions(paths []string, options ProcessOptions) (reporting.Stats, error) {
	var stats reporting.Stats
	errList := &reporting.ErrorList{}

	files, discoveryErrs := discovery.Discover(paths)
	for _, err := range discoveryErrs {
		errList.Append(err)
	}

	for _, path := range files {
		stats.Scanned++
		if err := p.processFile(path, &stats, options); err != nil {
			errList.Append(fmt.Errorf("%s: %w", path, err))
		}
	}

	stats.Errors = errList.Len()
	if errList.Len() > 0 {
		return stats, errList
	}
	return stats, nil
}

func (p *Processor) processFile(path string, stats *reporting.Stats, options ProcessOptions) error {
	importsFile, _, err := parser.ParseImports(path)
	if err != nil {
		stats.Skipped++
		return fmt.Errorf("parse imports: %w", err)
	}

	importInfo, ok := scanner.DetectTracingImport(importsFile)
	if !ok {
		original, readErr := os.ReadFile(path)
		if readErr != nil {
			stats.Skipped++
			return fmt.Errorf("read source file: %w", readErr)
		}
		if !bytes.Contains(original, []byte("StreamLength(")) {
			stats.Skipped++
			return nil
		}
	}

	file, fset, err := parser.ParseFile(path)
	if err != nil {
		stats.Skipped++
		return fmt.Errorf("parse file: %w", err)
	}

	changed := false
	ctx := transformer.Context{}
	if ok {
		ctx.TracingAlias = importInfo.Alias
	}
	for _, tr := range p.transformers {
		trChanged, trErr := tr.Transform(file, fset, ctx)
		if trErr != nil {
			stats.Skipped++
			return fmt.Errorf("transform %q: %w", tr.Name(), trErr)
		}
		changed = changed || trChanged
	}

	if !changed {
		stats.Skipped++
		return nil
	}

	rewritten, err := formatter.FormatAndFixImports(path, fset, file)
	if err != nil {
		stats.Skipped++
		return fmt.Errorf("format source: %w", err)
	}

	original, err := os.ReadFile(path)
	if err != nil {
		stats.Skipped++
		return fmt.Errorf("read original file: %w", err)
	}

	if bytes.Equal(original, rewritten) {
		stats.Skipped++
		return nil
	}

	if options.KeepOriginal {
		if err := os.WriteFile(path+".orig", original, 0o644); err != nil {
			stats.Skipped++
			return fmt.Errorf("write original backup file: %w", err)
		}
	}

	if err := os.WriteFile(path, rewritten, 0o644); err != nil {
		stats.Skipped++
		return fmt.Errorf("write file: %w", err)
	}

	stats.Modified++
	return nil
}
