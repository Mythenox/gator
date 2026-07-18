package main

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"log"
	"time"

	"github.com/google/uuid"
	"github.com/mythenox/gator/internal/database"
)

func handlerFollow(s *state, cmd command, user database.User) error {
	if len(cmd.Args) < 1 {
		return fmt.Errorf("Usage: %s <url>", cmd.Name)
	}

	feedUrl := cmd.Args[0]

	feed, err := s.db.GetOneFeed(context.Background(), feedUrl)
	if errors.Is(err, sql.ErrNoRows) {
		log.Fatal("provided url does not correspond to an existed feed in the database")
	} else if err != nil {
		return err
	}

	feedFollow, err := s.db.CreateFeedFollow(
		context.Background(),
		database.CreateFeedFollowParams{
			ID:        uuid.New(),
			CreatedAt: time.Now(),
			UpdatedAt: time.Now(),
			UserID:    uuid.NullUUID{UUID: user.ID, Valid: true},
			FeedID:    uuid.NullUUID{UUID: feed.ID, Valid: true},
		},
	)
	if err != nil {
		return err
	}

	fmt.Printf("%s successfully followed feed %s\n", user.Name, feed.Name)
	fmt.Println(feedFollow)
	return nil
}

func handlerListFollowing(s *state, cmd command, user database.User) error {
	if len(cmd.Args) > 0 {
		return fmt.Errorf("command %s does not take arguments", cmd.Name)
	}

	feeds, err := s.db.GetFeedFollowsForUser(context.Background(), user.Name)
	if err != nil {
		return fmt.Errorf("Error retrieving followed feeds: %w", err)
	}

	if len(feeds) == 0 {
		fmt.Printf("%s is not currently following any feeds\n", user.Name)
		return nil
	}

	fmt.Printf("feeds %s is currently following:\n", user.Name)

	for _, feed := range feeds {
		fmt.Printf("%s (%s)\n", feed.FeedName, feed.Url)
	}
	return nil
}
