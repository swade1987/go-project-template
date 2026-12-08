package common

import (
	"sync"

	"github.com/urfave/cli/v3"
)

const mainGroup = "_main_"

var (
	mu       sync.Mutex
	commands = map[string][]*cli.Command{}
)

// RegisterSubcommand registers a command under a named group, for commands that build their own
// subcommand tree.
func RegisterSubcommand(group string, command *cli.Command) {
	mu.Lock()
	defer mu.Unlock()

	commands[group] = append(commands[group], command)
}

// GetSubcommands returns the commands registered under a named group.
func GetSubcommands(group string) []*cli.Command {
	mu.Lock()
	defer mu.Unlock()

	return append([]*cli.Command(nil), commands[group]...)
}

// RegisterCommand registers a top-level command. Call it from the command package's init function.
func RegisterCommand(command *cli.Command) {
	RegisterSubcommand(mainGroup, command)
}

// GetCommands returns the registered top-level commands.
func GetCommands() []*cli.Command {
	return GetSubcommands(mainGroup)
}
