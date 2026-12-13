package main

import (
	"errors"
	"context"
	"gator/internal/database"
)

type command struct {
	Name	string
	Args	[]string
}

type commands struct {
	registeredCommands map[string]func(*state, command) error
}

func (c *commands) register(name string, f func(*state, command) error) {
	c.registeredCommands[name] = f
}

func (c *commands) run(s *state, cmd command) error {
	handler, exists := c.registeredCommands[cmd.Name] 
	if !exists {
		return errors.New("command not found, " + cmd.Name)
	}
	return handler(s, cmd)
}

func middlewareLoggedIn(handler func(*state, command, database.User) error) func(*state, command) error {
	return func (s *state, cmd command) error {
		user, err := s.db.GetUser(context.Background(), s.cfg.CurrentUserName)
		if err != nil {
			return err 
		}
		return handler(s, cmd, user)
	}
}
