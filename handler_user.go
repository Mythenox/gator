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

func handlerLogin(s *state, cmd command) error {
	if len(cmd.Args) == 0 {
		return fmt.Errorf("Usage: %s <name>", cmd.Name)
	}
	userName := cmd.Args[0]

	_, err := s.db.GetOneUser(context.Background(), userName)
	if errors.Is(err, sql.ErrNoRows) {
		log.Fatal("given username does not exist in the database")
	}

	err = s.cfg.SetUser(userName)
	if err != nil {
		return fmt.Errorf("couldn't set current user: %w", err)
	}

	fmt.Printf("User has been set to %s\n", userName)
	return nil
}

func handlerRegister(s *state, cmd command) error {
	if len(cmd.Args) == 0 {
		return fmt.Errorf("Usage: %s <name>", cmd.Name)
	}
	userName := cmd.Args[0]

	if user, _ := s.db.GetOneUser(context.Background(), userName); user.Name == userName {
		log.Fatalf("user with the name %s already exists", userName)
	}

	user, err := s.db.CreateUser(
		context.Background(),
		database.CreateUserParams{
			ID:        uuid.New(),
			CreatedAt: time.Now(),
			UpdatedAt: time.Now(),
			Name:      userName,
		},
	)
	if err != nil {
		return fmt.Errorf("couldn't register user %s: %w", userName, err)
	}

	err = s.cfg.SetUser(userName)
	if err != nil {
		return fmt.Errorf("couldn't set current user: %w", err)
	}

	fmt.Printf("registered user %s\n", userName)
	fmt.Printf("User data: %v\n", user)

	return nil
}
