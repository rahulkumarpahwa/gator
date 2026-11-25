package main

import "fmt"

type command struct {
	Name string
	Args []string
}

type commands struct {
	commandMap map[string]func(*state, command) error // this will map the command to the respective method it will call
}

func (c *commands) run(s *state, cmd command) error {

	fnx, ok := c.commandMap[cmd.Name]
	if !ok {
		return fmt.Errorf("command does not exists in commands")
	}

	return fnx(s, cmd)
}

func (c *commands) register(name string, f func(*state, command) error) {
	c.commandMap[name] = f
}