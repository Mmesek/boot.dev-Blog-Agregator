package commands

import (
	"fmt"
    "gator/internal/command"
    "gator/internal/state"
)

// Commands holds a map of command names to their handler functions
type Commands struct {
    handlers map[string]func(*state.State, command.Command) error
}

// NewCommands returns a new instance of Commands with an initialized map of handler functions
func NewCommands() *Commands {
    return &Commands{
        handlers: make(map[string]func(*state.State, command.Command) error),
    }
}

// Register registers a new handler function for a command name
func (c *Commands) Register(name string, f func(*state.State, command.Command) error) {
    c.handlers[name] = f
}

// Run runs a given command with the provided state if it exists
func (c *Commands) Run(s *state.State, cmd command.Command) error {
    handler, ok := c.handlers[cmd.Name]
    if !ok {
        return fmt.Errorf("unknown command: %s", cmd.Name)
    }

    return handler(s, cmd)
}
