# Architecture

## Overview

The project is organized as a composable AST-rewrite pipeline. The CLI layer maps user intent to a processor that discovers files, filters eligible inputs, applies transformers, and writes deterministic output.

## Execution Flow

1. `main.go` initializes the CLI command tree and runs it.
2. `internal/cli` handles command parsing and invokes `processor.Process`.
3. `internal/processor` orchestrates:
   - file discovery (`internal/discovery`);
   - import-only parsing (`internal/parser`);
   - tracing import/alias detection (`internal/scanner`);
   - full AST parsing (`internal/parser`);
   - rule execution (`internal/transformer` + `internal/transformers/...`);
   - formatting/import cleanup (`internal/formatter`);
   - conditional file writes;
   - summary/error aggregation (`internal/reporting`).

## Package Responsibilities

- `internal/discovery`: path expansion and recursive traversal (`./...`, globs, files, directories), with `_test.go` exclusion rules.
- `internal/scanner`: lightweight import lookup and alias extraction.
- `internal/transformer`: stable interface and context contract for rewrites.
- `internal/transformers/aws_smithy_go`: concrete tracing-removal rules.
- `internal/formatter`: `go/format` + import cleanup (`golang.org/x/tools/imports`).
- `internal/reporting`: run counters and non-fatal error aggregation.

## Transformation Pipeline Rationale

- **Imports-only parse first**: cheap eligibility filtering before full AST parse.
- **Alias-aware rewrites**: prevents hardcoding `tracing` and supports explicit aliases.
- **Statement-level filtering**: deterministic, local rewrites that are easy to extend.
- **Post-transform import cleanup**: ensures unused imports are removed and formatting is stable.
- **Write only on byte change**: avoids unnecessary file churn.

## Error Handling Model

- Per-file failures do not stop the run.
- All processing errors are collected and reported together.
- CLI exits non-zero when any errors were recorded.

## Extensibility

The architecture supports adding independent rule sets by implementing the transformer interface and registering additional transformers in CLI wiring without changing discovery, parser, formatter, or reporting logic.
