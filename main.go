package main

import (
	"fmt"

	"github.com/rahulkumarpahwa/gator/internal/config"
)

// NOTE: no auth in this app, anyone with postgres url (with its credentials) and name can start the app.

type state struct {
	Config *config.Config
}

func main() {

	cfg := config.Read("./")
	fmt.Println(cfg)

	cfg.SetUser("mango", "./")

	cfg = config.Read("./")
	fmt.Println(cfg)

}


