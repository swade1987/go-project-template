package common

import (
	"context"
	"fmt"
	"log/slog"
	"os"

	"github.com/urfave/cli/v3"
)

// Flags returns the global flags. Flags set on the root command apply to every subcommand.
func Flags() []cli.Flag {
	return []cli.Flag{
		&cli.StringFlag{
			Name:    "log-level",
			Usage:   "log level: debug, info, warn or error",
			Aliases: []string{"l"},
			Sources: cli.EnvVars("LOG_LEVEL"),
			Value:   "info",
		},
	}
}

// Before configures the default logger from the global flags. It runs before any command.
func Before(ctx context.Context, cmd *cli.Command) (context.Context, error) {
	level, err := ParseLogLevel(cmd.String("log-level"))
	if err != nil {
		return ctx, err
	}

	slog.SetDefault(slog.New(slog.NewJSONHandler(os.Stderr, &slog.HandlerOptions{Level: level})))

	return ctx, nil
}

// ParseLogLevel converts a level name such as "debug" or "warn" into a slog.Level.
func ParseLogLevel(s string) (slog.Level, error) {
	var level slog.Level
	if err := level.UnmarshalText([]byte(s)); err != nil {
		return level, fmt.Errorf("invalid log level %q: use debug, info, warn or error", s)
	}

	return level, nil
}
