package main

import (
	"context"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/mythenox/gator/internal/database"
)

func handlerAddFeed(s *state, cmd command, user database.User) error {
	if len(cmd.Args) < 2 {
		return fmt.Errorf("Usage: %s <feed name> <url>", cmd.Name)
	}

	feedName := cmd.Args[0]
	url := cmd.Args[1]

	userID := user.ID

	feed, err := s.db.CreateFeed(
		context.Background(),
		database.CreateFeedParams{
			ID:        uuid.New(),
			CreatedAt: time.Now(),
			UpdatedAt: time.Now(),
			Name:      feedName,
			Url:       url,
			UserID:    uuid.NullUUID{UUID: userID, Valid: true},
		},
	)
	if err != nil {
		return err
	}

	fmt.Printf("successfully added feed %s\n", feed.Name)

	cmd.Args = []string{url}
	err = handlerFollow(s, cmd, user)
	if err != nil {
		return err
	}

	return nil
}
