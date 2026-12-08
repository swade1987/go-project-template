package common

import (
	"log/slog"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestParseLogLevel(t *testing.T) {
	tests := map[string]slog.Level{
		"debug": slog.LevelDebug,
		"info":  slog.LevelInfo,
		"warn":  slog.LevelWarn,
		"error": slog.LevelError,
		"DEBUG": slog.LevelDebug,
	}

	for input, want := range tests {
		t.Run(input, func(t *testing.T) {
			got, err := ParseLogLevel(input)
			require.NoError(t, err)
			assert.Equal(t, want, got)
		})
	}
}

func TestParseLogLevelInvalid(t *testing.T) {
	_, err := ParseLogLevel("loud")
	assert.ErrorContains(t, err, `invalid log level "loud"`)
}
