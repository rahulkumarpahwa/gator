package main

import (
	"context"
	"fmt"
	"strconv"
	"time"

	"github.com/google/uuid"
	"github.com/rahulkumarpahwa/gator/internal/database"
)

func handlerAgg(s *state, cmd command) error {
	if len(cmd.Args) != 1 {
		return fmt.Errorf("usage: %s <time_between_reqs>\n write the duration like 1s, 1m, 1h\n", cmd.Name)
	}

	if cmd.Name != "agg" {
		return fmt.Errorf("command must be agg\n")
	}

	timeBetweenRequests, err := time.ParseDuration(cmd.Args[0])
	if err != nil {
		return err
	}

	ticker := time.NewTicker(timeBetweenRequests)
	for ; ; <-ticker.C {
		fmt.Printf("Collecting feeds every %v\n", timeBetweenRequests)
		err = s.ScrapeFeeds(context.Background())
		if err != nil {
			return err
		}
	}

}

func handlerAddFeed(s *state, cmd command, user database.User) error {
	if len(cmd.Args) != 2 {
		return fmt.Errorf("usage: %s <name> <url>\n", cmd.Name)
	}

	if cmd.Name != "addfeed" {
		return fmt.Errorf("command must be addfeed\n")
	}

	feed, err := s.db.CreateFeed(context.Background(), database.CreateFeedParams{
		ID:        uuid.New(),
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
		Name:      cmd.Args[0],
		Url:       cmd.Args[1],
		UserID:    user.ID,
	})

	if err != nil {
		return err
	}

	_, err = s.db.CreateFeedFollow(context.Background(), database.CreateFeedFollowParams{
		UserID: user.ID,
		FeedID: feed.ID,
	})

	if err != nil {
		return err
	}

	fmt.Printf("Feed Name : %s, Feed URL: %s, added for the UserID: %v...\n", feed.Name, feed.Url, feed.UserID.String()[:4])

	return nil
}

func handlerFeeds(s *state, cmd command) error {
	if len(cmd.Args) >= 1 {
		return fmt.Errorf("usage: %s\n", cmd.Name)
	}

	if cmd.Name != "feeds" {
		return fmt.Errorf("command must be feeds\n")
	}

	feedsWithUser, err := s.db.GetFeedsWithUser(context.Background())
	if err != nil {
		return err
	}

	for _, feed := range feedsWithUser {
		fmt.Printf("%s\n %s\n %s\n", feed.Name, feed.Url, feed.UserName)
	}
	return nil
}

func handlerFollows(s *state, cmd command, user database.User) error {
	if len(cmd.Args) != 1 {
		return fmt.Errorf("usage: %s <url>\n", cmd.Name)
	}

	if cmd.Name != "follow" {
		return fmt.Errorf("command must be follow\n")
	}

	feed, err := s.db.GetFeedWithUrl(context.Background(), cmd.Args[0])
	if err != nil {
		return err
	}

	feedsFollowRow, err := s.db.CreateFeedFollow(context.Background(), database.CreateFeedFollowParams{
		UserID: user.ID,
		FeedID: feed.ID,
	})
	if err != nil {
		return err
	}
	fmt.Printf("%s\n%s\n", feedsFollowRow.FeedName, feedsFollowRow.UserName)
	return nil
}

func handlerFollowing(s *state, cmd command, user database.User) error {
	if len(cmd.Args) > 1 {
		return fmt.Errorf("usage: %s\n", cmd.Name)
	}

	if cmd.Name != "following" {
		return fmt.Errorf("command must be following\n")
	}

	feedsFollowed, err := s.db.GetFeedFollowsForUser(context.Background(), user.Name)
	if err != nil {
		return err
	}

	for _, ff := range feedsFollowed {
		fmt.Printf("%s\n", ff.FeedName)
	}

	return nil
}

func handlerUnFollow(s *state, cmd command, user database.User) error {
	if len(cmd.Args) != 1 {
		return fmt.Errorf("usage: %s\n", cmd.Name)
	}

	if cmd.Name != "unfollow" {
		return fmt.Errorf("command must be unfollow\n")
	}

	feed, err := s.db.GetFeedWithUrl(context.Background(), cmd.Args[0])
	if err != nil {
		return err
	}

	return s.db.DeleteFeedFollowsForUserIDAndFeedID(context.Background(), database.DeleteFeedFollowsForUserIDAndFeedIDParams{
		UserID: user.ID,
		FeedID: feed.ID,
	})
}

func handlerBrowse(s *state, cmd command, user database.User) error {
	if len(cmd.Args) != 1 {
		return fmt.Errorf("usage: %s <limit>\n", cmd.Name)
	}

	if cmd.Name != "browse" {
		return fmt.Errorf("command must be browse\n")
	}

	limit := 2
	if cmd.Args[0] != "" {
		n, err := strconv.Atoi(cmd.Args[0])
		if err != nil {
			return err
		}
		limit = n
	}

	feeds, err := s.db.GetFeedFollowsForUser(context.Background(), user.Name)
	if err != nil {
		return err
	}

	for _, feed := range feeds {
		posts, err := s.db.GetPostsForUsers(context.Background(), database.GetPostsForUsersParams{
			FeedID: feed.FeedID,
			Limit:  int32(limit),
		})
		if err != nil {
			return err
		}

		for i, post := range posts {
			fmt.Printf("%d.\nTitle:%s\nDescription:%s\nURL:%s\nPublishedAt:%v\n", i, post.Title, post.Description.String, post.Url, post.PublishedAt.Time)
		}

	}
	return nil
}
