# ast

`ast` is a production-grade Go CLI that removes supported usages of `github.com/aws/smithy-go/tracing` via AST-based rewrites.

## Features

- Parses and rewrites Go code via `go/ast` (no regex/string rewriting).
- Detects tracing import alias correctly (`tracing`, `tr`, `smithytracing`, etc.).
- Removes supported patterns:
  - `ctx, span := <alias>.StartSpan(ctx, "RetryLoop")`
  - `span.End()`
  - `defer span.End()`
- Cleans up imports and formats output.
- Rewrites only changed files.
- Supports recursive discovery with `./...` and excludes `_test.go` unless explicitly passed.

## Build

```bash
go build .
```

## Usage

```bash
./ast version
./ast help
./ast aws-smithy-go [--verbose|-v] [--keep-original] file1.go
./ast aws-smithy-go [--verbose|-v] [--keep-original] path/*.go
./ast aws-smithy-go [--verbose|-v] [--keep-original] ./...
```

## Testing

```bash
go test ./...
```

## Dependencies

- `github.com/urfave/cli/v3` for CLI command/flag handling.
- `golang.org/x/tools/imports` for import cleanup after AST rewrites.
