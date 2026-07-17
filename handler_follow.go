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

func handlerFollow(s *state, cmd command) error {
	if len(cmd.Args) < 1 {
		return fmt.Errorf("Usage: %s <url>", cmd.Name)
	}

	feedUrl := cmd.Args[0]

	currentFeed, err := s.db.GetOneFeed(context.Background(), feedUrl)
	if errors.Is(err, sql.ErrNoRows) {
		log.Fatal("provided url does not correspond to an existed feed in the database")
	} else if err != nil {
		return err
	}

	currentUser, err := s.db.GetOneUser(context.Background(), s.cfg.CurrentUserName)
	if err != nil {
		return err
	}

	feedFollow, err := s.db.CreateFeedFollow(
		context.Background(),
		database.CreateFeedFollowParams{
			ID:        uuid.New(),
			CreatedAt: time.Now(),
			UpdatedAt: time.Now(),
			UserID:    uuid.NullUUID{UUID: currentUser.ID, Valid: true},
			FeedID:    uuid.NullUUID{UUID: currentFeed.ID, Valid: true},
		},
	)
	if err != nil {
		return err
	}

	fmt.Printf("%s successfully followed feed %s\n", currentUser.Name, currentFeed.Name)
	fmt.Println(feedFollow)
	return nil
}
