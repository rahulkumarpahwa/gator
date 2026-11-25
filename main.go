package main

import (
	"fmt"
	"os"

	"github.com/rahulkumarpahwa/gator/internal/config"
)

// NOTE: no auth in this app, anyone with postgres url (with its credentials) and name can start the app.

type state struct {
	Config *config.Config
}

func main() {

	cfg := config.Read("./")
	fmt.Println(cfg)

	st := state{
		Config: cfg,
	}

	cmds := commands{
		commandMap: make(map[string]func(*state, command) error),
	}

	cmds.register("login", handlerLogin)

	args := os.Args

	if len(args) < 2 {
		fmt.Println("not enough arguments. try again.")
		os.Exit(1)
	}

	
	switch args[1] {
	
	case "login":
		cmds.run(&st, command{
			Name : "login",
			Args: args[1:],
		})
	}


}
