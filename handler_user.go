package main

import "fmt"

func handlerLogin(s *state, cmd command) error {
	if cmd.Args == nil {
		return fmt.Errorf("login handler expects a single argument, the username.\n")
	}

	if cmd.Name != "login"{
		return fmt.Errorf("command must be login\n")
	}

	s.Config.CurrentUserName = cmd.Args[1]
	s.Config.SetUser(cmd.Args[1], "./" )

	fmt.Println("username has been set.")

	return nil
}