package main

import (
	"context"
	"fmt"

	"github.com/rahulkumarpahwa/gator/internal/feed"
)

func (s state) ScrapeFeeds(ctx context.Context) error {
	nextFeed, err := s.db.GetNextFeedToFetch(ctx)
	if err != nil {
		return err
	}

	err = s.db.MarkFeedFetched(ctx, nextFeed.ID)
	if err != nil {
		return err
	}

	rss, err := feed.FetchFeed(ctx, nextFeed.Url)
	if err != nil {
		return err
	}

	for _, item := range rss.Channel.Item {
		fmt.Printf("%s\n", item.Title)
	}

	return nil
}
