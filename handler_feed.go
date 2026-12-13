package main

import (
	"gator/internal/rss"
	"gator/internal/database"
	"fmt"
	"context"
	"time"
	"github.com/google/uuid"
)


func handlerAgg(s *state, cmd command) error {
	rssFeed, err := rss.FetchFeed(context.Background(), "https://www.wagslane.dev/index.xml")
	if err != nil {
		return err
	}
	fmt.Printf("%+v\n", *rssFeed)
	return nil
}

func handlerAddfeed(s *state, cmd command, user database.User) error {
	if len(cmd.Args) < 2 {
		return fmt.Errorf("takes two arguments; name, url")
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
	currentTime := time.Now()
	_, err = s.db.CreateFeedFollow(context.Background(), database.CreateFeedFollowParams{
		ID: uuid.New(),
		CreatedAt: currentTime,
		UpdatedAt: currentTime,
		UserID: user.ID,
		FeedID: feed.ID,
	}) 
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

func handlerFollow(s *state, cmd command, user database.User) error {
	if len(cmd.Args) < 1 {
		return fmt.Errorf("requires one argument")
	}
	
	feed, err := s.db.GetFeed(context.Background(), cmd.Args[0])
	if err != nil {
		return err
	}

	currentTime := time.Now()
	feedFollowParams := database.CreateFeedFollowParams {
		ID: uuid.New(),
		CreatedAt: currentTime,
		UpdatedAt: currentTime,
		UserID: user.ID,
		FeedID: feed.ID,
	}
	feedFollow, err := s.db.CreateFeedFollow(context.Background(), feedFollowParams)
	if err != nil {
		return fmt.Errorf("couldnt create a feed follow: %v", err)
	}
	
	fmt.Println("feed followed successfully:")
	fmt.Printf("* Feed: %s\n", feedFollow.FeedName)
	fmt.Printf("* User: %s\n", feedFollow.UserName)

	return nil
}

func handlerFollowing(s *state, _ command, user database.User) error {
	feedFollows, err := s.db.GetFeedFollowsForUser(context.Background(), user.ID)
	if err != nil {
		return err
	}
	fmt.Printf("feeds:\n")
	for _, feedFollow := range feedFollows {
		fmt.Printf("  * %s\n", feedFollow.FeedName)
	}
	return nil
}

func handlerUnfollow(s *state, cmd command, user database.User) error {
	if len(cmd.Args) < 1 {
		return fmt.Errorf("requires one argument")
	}

	feed, err := s.db.GetFeed(context.Background(), cmd.Args[0])
	if err != nil {
		return err
	}

	if err := s.db.DeleteFeedFollow(context.Background(), database.DeleteFeedFollowParams{UserID: user.ID, FeedID: feed.ID}); err != nil {
		return err
	}
	fmt.Printf("removed feed from %s\n", user.Name)
	return nil
}








