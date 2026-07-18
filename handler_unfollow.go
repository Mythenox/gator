package main

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"log"

	"github.com/google/uuid"
	"github.com/mythenox/gator/internal/database"
)

func handlerUnfollow(s *state, cmd command, user database.User) error {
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

	if feed.UserID.UUID != user.ID {
		fmt.Printf("%s is not currently following feed %s", user.Name, feed.Name)
		return nil
	}

	unfollowedFeed, err := s.db.UnfollowFeed(
		context.Background(),
		database.UnfollowFeedParams{
			UserID: uuid.NullUUID{UUID: user.ID, Valid: true},
			FeedID: uuid.NullUUID{UUID: feed.ID, Valid: true},
		},
	)
	if err != nil {
		return err
	}

	fmt.Printf("%s successfully unfollowed feed %s\n", user.Name, feed.Name)
	fmt.Println(unfollowedFeed)
	return nil
}
