package main

import (
	"context"
	"fmt"
	"os"

	appcli "github.com/omilevskyi/go/ast/internal/cli"
)

var version = "0.1.0"

func main() {
	app := appcli.New(version, os.Stdout, os.Stderr)
	if err := app.Run(context.Background(), os.Args); err != nil {
		_, _ = fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
