package main

import (
	"fmt"
	"log"
)

func handlerLogin(s *state, cmd command) error {
	if len(cmd.Args) != 1 {
		return fmt.Errorf("usage: %s <name>\n", cmd.Name)
	}

	if cmd.Name != "login"{
		return fmt.Errorf("command must be login\n")
	}

	err := s.Config.SetUser(cmd.Args[0])
	if err != nil {
		return err
	}

	log.Printf("%s username has been set.\n", cmd.Args[0])

	return nil
}