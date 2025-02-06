package rss

import (
	"context"
    "fmt"
    "io"
    "net/http"

    "encoding/xml"
    "html"
	"gator/internal/state"
)


func FetchFeed(ctx context.Context, feedURL string) (*state.RSSFeed, error) {
    req, err := http.NewRequestWithContext(ctx, http.MethodGet, feedURL, nil)
    if err != nil {
        return nil, err
    }

    req.Header.Set("User-Agent", "gator")

    resp, err := http.DefaultClient.Do(req)
    if err != nil {
        return nil, err
    }

    defer resp.Body.Close()

    if resp.StatusCode != http.StatusOK {
        return nil, fmt.Errorf("unexpected status code: %d", resp.StatusCode)
    }

    body, err := io.ReadAll(resp.Body)
    if err != nil {
        return nil, err
    }

    var feed state.RSSFeed
    err = xml.Unmarshal(body, &feed)
    if err != nil {
        return nil, err
    }

    feed.Channel.Title = html.UnescapeString(feed.Channel.Title)
    feed.Channel.Description = html.UnescapeString(feed.Channel.Description)

    for i := range feed.Channel.Item {
        feed.Channel.Item[i].Title = html.UnescapeString(feed.Channel.Item[i].Title)
        feed.Channel.Item[i].Description = html.UnescapeString(feed.Channel.Item[i].Description)
    }

    return &feed, nil
}

