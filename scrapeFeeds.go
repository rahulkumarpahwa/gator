package main

import (
	"context"
	"database/sql"
	"errors"
	"time"

	"github.com/google/uuid"
	"github.com/lib/pq"
	"github.com/rahulkumarpahwa/gator/internal/database"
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

		pubDate, err := time.Parse(time.DateTime, item.PubDate)
		if err != nil {
			return err
		}

		_, err = s.db.CreatePost(ctx, database.CreatePostParams{
			ID:          uuid.New(),
			Name:        nextFeed.ID.String(),
			CreatedAt:   time.Now(),
			UpdatedAt:   time.Now(),
			Title:       item.Title,
			Url:         item.Link,
			Description: nullString(item.Description),
			PublishedAt: nullTime(pubDate),
			FeedID:      nextFeed.ID,
		})

		if err != nil {
			var pqErr *pq.Error
			if errors.As(err, &pqErr) && pqErr.Code == "23505" {
				// duplicate — skip, it's already in the DB
				continue
			}

			return err
		}
	}

	return nil
}

func nullString(s string) sql.NullString {
	if s == "" {
		return sql.NullString{} // Valid=false → NULL
	}
	return sql.NullString{String: s, Valid: true}
}

func nullTime(t time.Time) sql.NullTime {
	if t.IsZero() {
		return sql.NullTime{} // Valid=false → NULL
	}
	return sql.NullTime{Time: t, Valid: true}
}
