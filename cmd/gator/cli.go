package main

import (
	"fmt"

	gconfig "github.com/VikFreeze/blog_aggregator/internal/config"
	"github.com/VikFreeze/blog_aggregator/internal/database"
)

// ---- 1. State -----------------------------------------------------------

// State is the application state that will be passed to all command handlers.
// For now it only holds a reference to the config.
type State struct {
	db   *database.Queries
	Conf *gconfig.Config
}

// ---- 2. Command -----------------------------------------------------------

// Command represents a parsed command line: the command name and its arguments.
type Command struct {
	Name string
	Args []string
}

// ---- 4. Commands registry ----------------------------------------------

// Commands holds a map of command names to their handler functions.
type Commands struct {
	handlers map[string]func(*State, Command) error
}

// Run executes a command if a handler is registered.
func (c *Commands) Run(s *State, cmd Command) error {
	h, ok := c.handlers[cmd.Name]
	if !ok {
		return fmt.Errorf("unknown command: %s", cmd.Name)
	}
	return h(s, cmd)
}

// Register adds a new handler to the registry.
func (c *Commands) Register(name string, h func(*State, Command) error) {
	if c.handlers == nil {
		c.handlers = make(map[string]func(*State, Command) error)
	}
	c.handlers[name] = h
}
