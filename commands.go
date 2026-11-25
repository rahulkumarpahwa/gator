package main

type command struct {
	Name string
	Args []string
	commandMap map[string]func(*state, command) error // this will map the command to the respective method it will call
}