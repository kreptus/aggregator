package main

import (
	"fmt"
	"strconv"
	"gator/internal/rss"
	"gator/internal/database"
	"context"
	"time"
	"log"
	"database/sql"
	"strings"
	"github.com/google/uuid"
)

func scrapeFeed(s *state) {
	feed, err := s.db.GetNextFeedToFetch(context.Background())
	if err != nil {
		log.Printf("couldn't get next feed from fetch: %v", err)
		return 
	}

	if err := s.db.MarkFeedFetched(context.Background(), feed.ID); err != nil {
		log.Printf("couln't mark feed %s as fetched: %v", feed.Name, err)
		return
	}
	
	rssFeed, err := rss.FetchFeed(context.Background(), feed.Url)	
	if err != nil {
		log.Printf("couldn't collect feed %s: %v", feed.Name, err)
		return
	}

	

	fmt.Printf("%s\n", rssFeed.Channel.Title)
	currentTime := time.Now()
	for _, rssItem := range rssFeed.Channel.Item {
		pubDate := sql.NullTime{}
		if t, err := parsePubDate(rssItem.PubDate); err == nil {
			pubDate = sql.NullTime{
				Time: t,
				Valid: true,
			}
		}
		description := sql.NullString{
			String: rssItem.Description,
			Valid: rssItem.Description != "",
		}
		_, err = s.db.CreatePost(
			context.Background(),
			database.CreatePostParams{
				ID:						uuid.New(),
				CreatedAt:		currentTime,
				UpdatedAt:		currentTime,
				Title:				rssItem.Title,
				Url:					rssItem.Link,
				Description:	description,
				PublishedAt:	pubDate,
				FeedID:				feed.ID,
			},
		)
		if err != nil {
			if strings.Contains(err.Error(), "duplicate key value violates unique constraint") {
				continue
			}
			log.Printf("failed to create post: %v", err)
		}
	}
}

func parsePubDate(dateStr string) (time.Time, error) {
	if dateStr == "" {
		return time.Time{}, fmt.Errorf("empty date")
	}
	formats := []string{
		time.RFC1123Z,
		time.RFC1123,
		time.RFC822Z,
		time.RFC822,
		time.RFC3339,
	}
	for _, format := range formats {
		if t, err := time.Parse(format, dateStr); err == nil {
			return t, nil
		}
	}
	return time.Time{}, fmt.Errorf("unable to parse date: %s", dateStr)
}

func handlerAgg(s *state, cmd command) error {
	if len(cmd.Args) < 1 {
		return fmt.Errorf("expected single argument, time. e.g 1s; 1m; 1h")
	}
	
	timeBetweenRequests, err := time.ParseDuration(cmd.Args[0])
	if err != nil {
		return err
	}
	fmt.Printf("Collecting feeds every %v\n", timeBetweenRequests)

	ticker := time.NewTicker(timeBetweenRequests)

	for ; ; <-ticker.C {
		scrapeFeed(s)
	}
	return nil
}

func handlerBrowse(s *state, cmd command, user database.User) error {
	limit := 2
	if len(cmd.Args) > 0 {
		parsedLimit, err := strconv.Atoi(cmd.Args[0])
		if err != nil {
			return err
		}
		limit = parsedLimit
	}
	posts, err := s.db.GetPostsForUser(
		context.Background(), 
		database.GetPostsForUserParams{
			UserID: user.ID,
			Limit: int32(limit),
		},
	)
	if err != nil {
		return err
	}
	fmt.Printf("found %d posts for user %s:\n", len(posts), user.Name)
	for _, post := range posts {
		fmt.Printf("%s - %s\n", post.PublishedAt.Time.Format("Mon Jan 2"), post.Title)
		fmt.Printf("- %s:\n", post.Title)
		fmt.Printf("	%v\n", post.Description.String)
		fmt.Printf("link: %s\n", post.Url)
		fmt.Println("---")
	}
	return nil
}
