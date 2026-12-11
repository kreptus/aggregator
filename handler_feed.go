package main

import (
	"gator/internal/rss"
	"gator/internal/database"
	"fmt"
	"context"
)


func handlerAgg(s *state, cmd command) error {
	rssFeed, err := rss.FetchFeed(context.Background(), "https://www.wagslane.dev/index.xml")
	if err != nil {
		return err
	}
	fmt.Printf("%+v\n", *rssFeed)
	return nil
}

func handlerAddfeed(s *state, cmd command) error {
	if len(cmd.Args) < 2 {
		return fmt.Errorf("takes two arguments; name, url")
	}

	user, err := s.db.GetUser(context.Background(), s.cfg.CurrentUserName)
	if err != nil {
		return err 
	}

	feedParams := database.CreateFeedParams{
		Name: cmd.Args[0],
		Url: cmd.Args[1],
		UserID: user.ID,
	}

	feed, err := s.db.CreateFeed(context.Background(), feedParams)
	if err != nil {
		return err
	}

	fmt.Println("Feed:")
	fmt.Printf("%+v\n", feed)
	
	return nil
}

func handlerFeeds(s *state, _ command) error {
	feeds, err := s.db.GetFeeds(context.Background())
	if err != nil {
		return err
	}
	for _, feed := range feeds {
		username, err := s.db.GetUserName(context.Background(), feed.UserID)
		if err != nil {
			return err
		}
		fmt.Printf("\nname: %s\nurl: %s\ncreator: %s\n", feed.Name, feed.Url, username)
	}
	return nil
}
