package main

import (
	"bytes"
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

const appName = "app"

// execute runs the application with the given arguments, as if typed after the binary name.
func execute(args ...string) (string, error) {
	var out bytes.Buffer

	app := newApp(appName)
	app.Writer = &out

	err := app.Run(context.Background(), append([]string{appName}, args...))

	return out.String(), err
}

func TestExampleCommand(t *testing.T) {
	_, err := execute("example")
	require.NoError(t, err)
}

func TestLogLevelFlag(t *testing.T) {
	_, err := execute("--log-level", "debug", "example")
	require.NoError(t, err)
}

func TestInvalidLogLevel(t *testing.T) {
	_, err := execute("--log-level", "loud", "example")
	assert.ErrorContains(t, err, "invalid log level")
}

func TestUnknownCommand(t *testing.T) {
	_, err := execute("nosuch")
	assert.ErrorContains(t, err, `unknown command "nosuch"`)
}

func TestNoCommandShowsHelp(t *testing.T) {
	out, err := execute()
	require.NoError(t, err)
	assert.Contains(t, out, "example")
}

func TestVersionFlag(t *testing.T) {
	out, err := execute("--version")
	require.NoError(t, err)
	assert.Contains(t, out, "v0.0.0-dev")
}

func TestRunReturnsExitCode(t *testing.T) {
	assert.Equal(t, 0, run([]string{appName, "example"}))
	assert.Equal(t, 1, run([]string{appName, "--log-level=loud", "example"}))
}
