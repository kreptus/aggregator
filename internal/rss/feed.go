package rss

import (
	"context"
	"net/http"
	"encoding/xml"
	"fmt"
	"time"
	"io"
	"html"
)

type RSSFeed struct {
	Channel struct {
		Title				string		`xml:"title"`
		Link				string		`xml:"link"`
		Description	string		`xml:"description"`
		Item				[]RSSItem	`xml:"item"`
	} `xml:"channel"`
}

type RSSItem struct {
	Title				string	`xml:"title"`
	Link				string	`xml:"link"`
	Description	string	`xml:"description"`
	PubDate			string	`xml:"pubDate"`
}
		
func FetchFeed(ctx context.Context, feedURL string) (*RSSFeed, error) {
	req, err := http.NewRequestWithContext(ctx, "GET", feedURL, nil)
	if err != nil {
		return nil, fmt.Errorf("failed request with context, %v", err)
	}
	
	client := &http.Client{
		Timeout: 10 * time.Second,
	}

	req.Header.Set("User-Agent", "gator")

	resp, err := client.Do(req)
	if err != nil {
		return nil, err
	}

	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, err
	}

	feed := RSSFeed{}
	if err := xml.Unmarshal(body, &feed); err != nil {
		return nil, err
	}
	feed.Channel.Title = html.UnescapeString(feed.Channel.Title)
	feed.Channel.Description = html.UnescapeString(feed.Channel.Description)
	for i, item := range feed.Channel.Item {
		feed.Channel.Item[i].Title = html.UnescapeString(item.Title)
		feed.Channel.Item[i].Description = html.UnescapeString(item.Description)
	}
	return &feed, nil
}
