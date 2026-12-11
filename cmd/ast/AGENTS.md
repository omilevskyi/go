# AGENTS.md

## Project Purpose

This project provides a CLI (`ast`) that removes supported `github.com/aws/smithy-go/tracing` usages from Go source files through AST transformations.

## Architecture Overview

- `main.go`: process entrypoint.
- `internal/cli`: command definitions and wiring.
- `internal/discovery`: resolves CLI path inputs to concrete files.
- `internal/parser`: Go parser wrappers.
- `internal/scanner`: import eligibility and alias detection.
- `internal/transformer`: transformer interface and context.
- `internal/transformers/aws_smithy_go`: smithy tracing rewrite rules.
- `internal/formatter`: source formatting and import cleanup.
- `internal/processor`: end-to-end execution pipeline.
- `internal/reporting`: run stats and aggregated errors.

## Processing Pipeline

1. Discover files from CLI args.
2. Parse imports only.
3. Skip files without `github.com/aws/smithy-go/tracing`.
4. Parse full AST.
5. Run configured transformers.
6. Cleanup imports + format source.
7. Write file only if bytes changed.
8. Aggregate stats/errors.

## Transformer Design

- All rewrites implement `transformer.Transformer`.
- Transformer context is file-scoped (`transformer.Context`) and currently carries resolved tracing alias.
- Add rules by extending a transformer package or adding new transformer packages and wiring them in `internal/cli`.

## Current AST Rules (aws-smithy-go)

- Remove `ctx, span := <alias>.StartSpan(...)`.
- Remove `span.End()`.
- Remove `defer span.End()`.

## How To Add A New Transformer

1. Add a new package under `internal/transformers/<name>`.
2. Implement `transformer.Transformer`.
3. Keep rules statement-safe and deterministic.
4. Add unit tests for each rule shape and edge case.
5. Register the transformer in command wiring (`internal/cli`).
6. Add/adjust integration tests in `internal/processor`.

## Testing Expectations

- Unit tests for discovery, alias detection, and AST rules.
- Integration tests for parse→transform→format pipeline.
- `go test ./...` must pass before merge.

## Dependency Policy

- Prefer stdlib.
- Add third-party dependencies only when strongly justified and well-maintained.
- Keep dependency surface small.

## CLI Conventions

- Command set: `version`, `help`, `aws-smithy-go`.
- `aws-smithy-go` accepts one or more paths.
- `--verbose`/`-v` prints summary counters.
- Non-zero exit when any file-level errors occur.

## Future Extension Guidelines

- Keep rewrite logic AST-based only.
- Preserve separation between discovery, parsing, transformation, formatting, and reporting.
- Avoid coupling rule logic to path/CLI concerns.
