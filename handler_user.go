package main

import (
	"context"
	"fmt"
	"log"
	"time"

	"github.com/google/uuid"

	"github.com/rahulkumarpahwa/gator/extra"
	"github.com/rahulkumarpahwa/gator/internal/database"
)

// handles the login and set the username in config
func handlerLogin(s *state, cmd command) error {
	if len(cmd.Args) != 1 {
		return fmt.Errorf("usage: %s <name>\n", cmd.Name)
	}

	if cmd.Name != "login" {
		return fmt.Errorf("command must be login\n")
	}

	user, err := s.db.GetUser(context.Background(), cmd.Args[0])
	if err != nil {
		return err
	}

	err = s.Config.SetUser(user.Name)
	if err != nil {
		return err
	}

	// extra need to be removed later
	extra.CopyToRoot(".gatorconfig.json")

	log.Printf("%s username has been set.\n", cmd.Args[0])

	return nil
}

// registers the new user in postgres
func handlerRegister(s *state, cmd command) error {
	if len(cmd.Args) != 1 {
		return fmt.Errorf("usage: %s <name>\n", cmd.Name)
	}

	if cmd.Name != "register" {
		return fmt.Errorf("command must be register\n")
	}

	err := s.Config.SetUser(cmd.Args[0])
	if err != nil {
		return err
	}

	user, err := s.db.CreateUser(context.Background(), database.CreateUserParams{
		ID:        uuid.New(),
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
		Name:      cmd.Args[0],
	})
	if err != nil {
		return err
	}

	// extra need to be removed later
	extra.CopyToRoot(".gatorconfig.json")

	log.Printf("%s has been registered at %v", user.Name, user.CreatedAt)

	return nil
}

func handlerReset(s *state, cmd command) error {
	if len(cmd.Args) >=1 {
		return fmt.Errorf("usage: %s\n", cmd.Name)
	}

	if cmd.Name != "reset" {
		return fmt.Errorf("command must be reset\n")
	}

	err := s.db.DeleteUsers(context.Background())

	if err != nil {
		return err
	}

	log.Printf("all users has been reset at %v", time.Now().Format("2006-01-02 15:04:05"))

	return nil
}

func handlerUsers(s *state, cmd command) error {
	if len(cmd.Args) >= 1 {
		return fmt.Errorf("usage: %s\n", cmd.Name)
	}

	if cmd.Name != "users" {
		return fmt.Errorf("command must be users\n")
	}

	users, err := s.db.GetUsers(context.Background())
	if err != nil {
		return err
	}

	for _, user := range users {
		if s.Config.CurrentUserName == user.Name {
			fmt.Printf("* %s (current)\n", user.Name)
			continue
		}
		fmt.Printf("* %s", user.Name)
	}

	return nil
}
