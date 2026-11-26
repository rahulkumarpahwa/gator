package main

import (
	"log"
	"os"

	"github.com/rahulkumarpahwa/gator/internal/config"
)

// NOTE: no auth in this app, anyone with postgres url (with its credentials) and name can start the app.

type state struct {
	Config *config.Config
}

func main() {

	cfg := config.Read("./")

	st := state{
		Config: cfg,
	}

	cmds := commands{
		commandMap: make(map[string]func(*state, command) error),
	}

	cmds.register("login", handlerLogin)

	if len(os.Args) < 2 {
		log.Fatal("Usage: cli <command> [args...]")
	}

	cmdName := os.Args[1]
	cmdArgs := os.Args[2:]

	switch cmdName {
	case "login":
		err := cmds.run(&st, command{
			Name: "login",
			Args: cmdArgs,
		})
		if err != nil {
			log.Printf("%v", err)
		}
	}
}
