package main

import (
	"context"
	"fmt"
	"log"
)

func handlerReset(s *state, cmd command) error {
	if len(cmd.Args) > 0 {
		return fmt.Errorf("command %s does not take arguments", cmd.Name)
	}

	err := s.db.ResetUsers(context.Background())
	if err != nil {
		log.Fatalf("unable to reset users table: %v", err)
	}

	fmt.Println("successfully reset table users")
	return nil
}
