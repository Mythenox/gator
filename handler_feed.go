package main

import (
	"context"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/mythenox/gator/internal/database"
)

func handlerAddFeed(s *state, cmd command) error {
	if len(cmd.Args) < 2 {
		return fmt.Errorf("Usage: %s <name> <url>", cmd.Name)
	}

	currentUser := s.cfg.CurrentUserName

	name := cmd.Args[0]
	url := cmd.Args[1]

	user, err := s.db.GetOneUser(context.Background(), currentUser)
	if err != nil {
		return err
	}

	userID := user.ID

	feed, err := s.db.CreateFeed(
		context.Background(),
		database.CreateFeedParams{
			ID:        uuid.New(),
			CreatedAt: time.Now(),
			UpdatedAt: time.Now(),
			Name:      name,
			Url:       url,
			UserID:    uuid.NullUUID{UUID: userID, Valid: true},
		},
	)
	if err != nil {
		return err
	}

	fmt.Println(feed)
	return nil
}
