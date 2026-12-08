package common

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/urfave/cli/v3"
)

func TestRegisterCommand(t *testing.T) {
	before := len(GetCommands())

	cmd := &cli.Command{Name: "test"}
	RegisterCommand(cmd)

	commands := GetCommands()
	assert.Len(t, commands, before+1)
	assert.Same(t, cmd, commands[len(commands)-1])
}

func TestRegisterSubcommand(t *testing.T) {
	cmd := &cli.Command{Name: "child"}
	RegisterSubcommand("group", cmd)

	assert.Equal(t, []*cli.Command{cmd}, GetSubcommands("group"))
	assert.Empty(t, GetSubcommands("missing"))
}

func TestGetCommandsReturnsCopy(t *testing.T) {
	RegisterCommand(&cli.Command{Name: "copy"})

	commands := GetCommands()
	commands[0] = nil

	assert.NotNil(t, GetCommands()[0])
}
