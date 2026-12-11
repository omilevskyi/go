// Package cli wires command definitions to the processing pipeline.
package cli

import (
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"time"

	"github.com/urfave/cli/v3"

	"github.com/omilevskyi/go/ast/internal/processor"
	"github.com/omilevskyi/go/ast/internal/reporting"
	awsmithygo "github.com/omilevskyi/go/ast/internal/transformers/aws_smithy_go"
)

// New builds the CLI application command tree.
func New(version string, stdout, stderr io.Writer) *cli.Command {
	return &cli.Command{
		Name:    "ast",
		Usage:   "AST-based Go source refactoring utility",
		Version: version,
		Commands: []*cli.Command{
			versionCommand(version, stdout),
			awsSmithyGoCommand(stdout, stderr),
		},
	}
}

func versionCommand(version string, out io.Writer) *cli.Command {
	return &cli.Command{
		Name:  "version",
		Usage: "Print version",
		Action: func(context.Context, *cli.Command) error {
			_, err := fmt.Fprintln(out, version)
			return err
		},
	}
}

func awsSmithyGoCommand(stdout, stderr io.Writer) *cli.Command {
	return &cli.Command{
		Name:      "aws-smithy-go",
		Usage:     "Remove supported github.com/aws/smithy-go/tracing usages from Go files",
		ArgsUsage: "<path> [<path>...]",
		Flags: []cli.Flag{
			&cli.BoolFlag{
				Name:    "verbose",
				Aliases: []string{"v"},
				Usage:   "Print processing summary",
			},
			&cli.StringFlag{
				Name:    "directory",
				Aliases: []string{"C"},
				Usage:   "Change to directory before processing paths",
			},
			&cli.BoolFlag{
				Name:  "keep-original",
				Usage: "When a file is modified, keep original as <file>.orig",
			},
		},
		Action: func(_ context.Context, cmd *cli.Command) (actionErr error) {
			dir := cmd.String("directory")
			if dir != "" {
				cwd, err := os.Getwd()
				if err != nil {
					return fmt.Errorf("get current directory: %w", err)
				}
				if err := os.Chdir(dir); err != nil {
					return fmt.Errorf("change directory to %q: %w", dir, err)
				}
				defer func() {
					if err := os.Chdir(cwd); err != nil {
						restoreErr := fmt.Errorf("restore directory to %q: %w", cwd, err)
						if actionErr == nil {
							actionErr = restoreErr
							return
						}
						actionErr = errors.Join(actionErr, restoreErr)
					}
				}()
			}

			paths := cmd.Args().Slice()
			if len(paths) == 0 {
				return errors.New("at least one path is required")
			}

			p := processor.New(awsmithygo.New())
			start := time.Now()
			stats, err := p.ProcessWithOptions(paths, processor.ProcessOptions{
				KeepOriginal: cmd.Bool("keep-original"),
			})
			stats.DurationMillis = time.Since(start).Milliseconds()

			if cmd.Bool("verbose") {
				if _, writeErr := fmt.Fprintln(stdout, stats.Summary()); writeErr != nil {
					return writeErr
				}
			}

			if err == nil {
				return nil
			}

			var errList *reporting.ErrorList
			if errors.As(err, &errList) {
				if detailed := errList.DetailedError(); detailed != "" {
					if _, writeErr := fmt.Fprintln(stderr, detailed); writeErr != nil {
						return writeErr
					}
				}
				return fmt.Errorf("completed with %d error(s)", errList.Len())
			}

			return err
		},
	}
}
