# Contributing

## Build

```bash
go build .
```

## Test

```bash
go test ./...
```

## Coding Conventions

- Follow idiomatic Go style.
- Keep AST transformations in dedicated transformer packages.
- Preserve package boundaries:
  - discovery (inputs)
  - parser/scanner (eligibility)
  - transformer (rewrites)
  - formatter (output normalization)
  - processor/reporting (orchestration/results)
- Use clear names and targeted, actionable error messages.

## Formatting Requirements

- Source must remain gofmt-compatible.
- Rewrites must run through the project formatting/import-cleanup flow.

## Adding a New AST Transformation

1. Implement a new transformer under `internal/transformers/<name>`.
2. Conform to `internal/transformer.Transformer`.
3. Add unit tests for each rule shape and aliases/edge cases.
4. Register the transformer in `internal/cli`.
5. Add integration coverage in `internal/processor`.

## Review Expectations

- No regex/string-based source rewriting for code changes.
- Keep changes surgical and deterministic.
- Ensure `go test ./...` passes.
- Maintain backward-compatible CLI behavior unless intentionally changed.
