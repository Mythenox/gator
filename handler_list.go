package main

import (
	"context"
	"fmt"
	"log"
)

func handlerListUsers(s *state, cmd command) error {
	if len(cmd.Args) > 0 {
		return fmt.Errorf("command %s does not take arguments", cmd.Name)
	}

	users, err := s.db.GetUsers(context.Background())
	if err != nil {
		log.Fatalf("unable to get user records: %v", err)
	}

	currentUser := s.cfg.CurrentUserName

	for _, user := range users {
		if user.Name == currentUser {
			fmt.Printf("* %s (current)\n", user.Name)
		} else {
			fmt.Printf("* %s\n", user.Name)
		}
	}
	return nil
}

func handlerListFeeds(s *state, cmd command) error {
	if len(cmd.Args) > 0 {
		return fmt.Errorf("command %s does not take arguments", cmd.Name)
	}

	feeds, err := s.db.GetFeeds(context.Background())
	if err != nil {
		log.Fatalf("unable to get feeds records: %v", err)
	}

	for _, feed := range feeds {
		createdBy, err := s.db.GetUserByID(context.Background(), feed.UserID.UUID)
		if err != nil {
			log.Fatalf("unable to fetch user name: %v", err)
		}

		fmt.Printf("Name: %s\n", feed.Name)
		fmt.Printf("URL: %s\n", feed.Url)
		fmt.Printf("Created by: %s\n", createdBy.Name)
		fmt.Println()
	}

	return nil
}
