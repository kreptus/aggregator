package main

import (
	"errors"
	"fmt"
	"time"
	"encoding/json"
	"gator/internal/database"
	"context"
	"github.com/google/uuid"
)

func handlerLogin(s *state, cmd command) error {
	if len(cmd.Args) == 0 {
		return errors.New("expected an argument, got none")
	}

	
	user, err := s.db.GetUser(context.Background(), cmd.Args[0])
	if err != nil {
		return err
	}

	if err := s.cfg.SetUser(user.Name); err != nil {
		return err
	}
	fmt.Printf("user has been set\n")
	return nil
}

func handlerRegister(s *state, cmd command) error {
	if len(cmd.Args) != 1 {
		return errors.New("expected one argument, the username")
	}
	currentTime := time.Now()
	userParams := database.CreateUserParams{
		ID: uuid.New(),
		CreatedAt: currentTime,
		UpdatedAt: currentTime,
		Name: cmd.Args[0],
	}

	user, err := s.db.CreateUser(context.Background(), userParams)
	if err != nil {
		return err
	}

	if err := s.cfg.SetUser(user.Name); err != nil {
		return err
	}

	fmt.Println("user created successfully:")
	prettyJSON, err := json.MarshalIndent(user, "", "  ")
	if err != nil {
		return err 
	}
	fmt.Println(string(prettyJSON))
	return nil
}

func handlerReset(s *state, _ command) error {
	if err := s.db.DeleteUsers(context.Background()); err != nil {
		return fmt.Errorf("failed to delete all users, %v", err)
	}
	fmt.Println("deleted all users")
	return nil
}

func handlerUsers(s *state, _ command) error {
	users, err := s.db.GetUsers(context.Background())
	if err != nil {
		return fmt.Errorf("failed to get users, %v", err)
	}
	current_user := s.cfg.GetName()
	for _, user := range users {
		if user.Name != current_user {
			fmt.Printf("* %s\n", user.Name)
		} else {
			fmt.Printf("* %s (current)\n", current_user)
		}
	}
	return nil
}


