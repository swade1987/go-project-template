package main

import (
	"context"
	"fmt"
	"log/slog"
	"os"
	"os/signal"
	"path/filepath"
	"syscall"

	"github.com/urfave/cli/v3"

	"github.com/swade1987/go-project-template/pkg/common"

	// Commands register themselves with the common package from their init functions.
	_ "github.com/swade1987/go-project-template/pkg/commands/example"
)

func main() {
	os.Exit(run(os.Args))
}

// run executes the application and returns the process exit code. It is split out of main so the
// deferred signal cleanup runs before os.Exit.
func run(args []string) int {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	if err := newApp(filepath.Base(args[0])).Run(ctx, args); err != nil {
		slog.Error("application error", slog.Any("error", err))
		return 1
	}

	return 0
}

// newApp builds the root command from the commands registered with the common package.
func newApp(name string) *cli.Command {
	return &cli.Command{
		Name:     name,
		Usage:    "an opinionated Go project template",
		Version:  common.AppVersion.Summary,
		Authors:  []any{"Steve Wade"},
		Flags:    common.Flags(),
		Before:   common.Before,
		Commands: common.GetCommands(),
		Action: func(_ context.Context, cmd *cli.Command) error {
			if cmd.Args().Present() {
				return fmt.Errorf("unknown command %q", cmd.Args().First())
			}

			return cli.ShowRootCommandHelp(cmd)
		},
	}
}
