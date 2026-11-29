package main

import (
	"log"
	"os"

	"database/sql"

	_ "github.com/lib/pq"
	"github.com/rahulkumarpahwa/gator/internal/config"
	"github.com/rahulkumarpahwa/gator/internal/database"
)

// NOTE: no auth in this app, anyone with postgres url (with its credentials) and name can start the app.

type state struct {
	Config *config.Config
	db     *database.Queries
}

func main() {
	cfg := config.Read("./")

	db, err := sql.Open("postgres", cfg.DBUrl)
	if err != nil {
		log.Fatalf("error opening db %v", err)
	}

	queries := database.New(db)

	st := state{
		Config: cfg,
		db:     queries,
	}

	cmds := commands{
		commandMap: make(map[string]func(*state, command) error),
	}

	cmds.register("login", handlerLogin)
	cmds.register("register", handlerRegister)
	cmds.register("reset", handlerReset)
	cmds.register("users", handlerUsers)
	cmds.register("agg", handlerAgg)
	cmds.register("addfeed", st.middlewareLoggedIn(handlerAddFeed))
	cmds.register("feeds", handlerFeeds)
	cmds.register("follow", st.middlewareLoggedIn(handlerFollows))
	cmds.register("following", st.middlewareLoggedIn(handlerFollowing))
	cmds.register("unfollow", st.middlewareLoggedIn(handlerUnFollow))
	cmds.register("browse", st.middlewareLoggedIn(handlerBrowse))

	if len(os.Args) < 2 {
		log.Fatal("Usage: cli <command> [args...]")
	}

	cmdName := os.Args[1]
	cmdArgs := os.Args[2:]

	switch cmdName {
	case "login":
		err := cmds.run(&st, command{
			Name: cmdName,
			Args: cmdArgs,
		})
		if err != nil {
			log.Fatalf("%v\n", err)
		}

	case "register":
		err := cmds.run(&st, command{
			Name: cmdName,
			Args: cmdArgs,
		})
		if err != nil {
			log.Fatalf("%v\n", err)
		}

	case "reset":
		err := cmds.run(&st, command{
			Name: cmdName,
			Args: cmdArgs,
		})
		if err != nil {
			log.Fatalf("%v\n", err)
		}

	case "users":
		err := cmds.run(&st, command{
			Name: cmdName,
			Args: cmdArgs,
		})
		if err != nil {
			log.Fatalf("%v\n", err)
		}

	case "agg":
		err := cmds.run(&st, command{
			Name: cmdName,
			Args: cmdArgs,
		})
		if err != nil {
			log.Fatalf("%v\n", err)
		}

	case "addfeed":
		err := cmds.run(&st, command{
			Name: cmdName,
			Args: cmdArgs,
		})
		if err != nil {
			log.Fatalf("%v\n", err)
		}

	case "feeds":
		err := cmds.run(&st, command{
			Name: cmdName,
			Args: cmdArgs,
		})
		if err != nil {
			log.Fatalf("%v\n", err)
		}

	case "follow":
		err := cmds.run(&st, command{
			Name: cmdName,
			Args: cmdArgs,
		})
		if err != nil {
			log.Fatalf("%v\n", err)
		}

	case "following":
		err := cmds.run(&st, command{
			Name: cmdName,
			Args: cmdArgs,
		})
		if err != nil {
			log.Fatalf("%v\n", err)
		}

	case "unfollow":
		err := cmds.run(&st, command{
			Name: cmdName,
			Args: cmdArgs,
		})
		if err != nil {
			log.Fatalf("%v\n", err)
		}

	case "browse":
		err := cmds.run(&st, command{
			Name: cmdName,
			Args: cmdArgs,
		})
		if err != nil {
			log.Fatalf("%v\n", err)
		}


	default:
		log.Fatalf("%s - invalid command\n", cmdName)

	}
}
