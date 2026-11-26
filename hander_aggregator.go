package main

import (
	"context"
	"fmt"

	"github.com/rahulkumarpahwa/gator/internal/feed"
)

func handlerAgg(s *state, cmd command) error {
	if len(cmd.Args) >= 1 {
		return fmt.Errorf("usage: %s \n", cmd.Name)
	}

	if cmd.Name != "agg" {
		return fmt.Errorf("command must be agg\n")
	}

	feed, err := feed.FetchFeed(context.Background(), "https://www.wagslane.dev/index.xml")
	if err != nil {
		return err
	}

	fmt.Println(feed)

	return nil
}
