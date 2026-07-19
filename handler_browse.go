package main

import (
	"context"
	"errors"
	"fmt"
	"strconv"

	"github.com/mythenox/gator/internal/database"
)

func handlerBrowse(s *state, cmd command, user database.User) error {
	if len(cmd.Args) > 1 {
		return fmt.Errorf("Usage: %s <limit>", cmd.Name)
	}

	var limit int

	if len(cmd.Args) == 0 {
		limit = 2
	} else {
		var err error
		limit, err = strconv.Atoi(cmd.Args[0])
		if err != nil {
			return errors.New("limit argument must be an integer (base 10)")
		}
	}

	fmt.Printf("browsing posts for user %s\n", user.Name)

	posts, err := s.db.GetPostsForUser(
		context.Background(),
		database.GetPostsForUserParams{
			Name:  user.Name,
			Limit: int32(limit),
		},
	)
	if err != nil {
		return err
	}

	for _, post := range posts {
		fmt.Printf("%s (%s)\n", post.Title, post.Url)
		fmt.Println(post.Description.String)
		fmt.Println()
	}

	return nil
}
