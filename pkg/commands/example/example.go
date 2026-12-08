// Package example is a placeholder command. Replace it with your own commands.
package example

import (
	"context"
	"log/slog"

	"github.com/urfave/cli/v3"

	"github.com/swade1987/go-project-template/pkg/common"
)

// Execute runs the example command.
func Execute(ctx context.Context, _ *cli.Command) error {
	slog.InfoContext(ctx, "example called")
	return nil
}

func init() {
	common.RegisterCommand(&cli.Command{
		Name:        "example",
		Usage:       "example command",
		Description: "An example command for go-project-template. Replace it with your own.",
		Action:      Execute,
	})
}
