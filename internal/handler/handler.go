package handler

import (
    "fmt"
    "gator/internal/command"
    "gator/internal/state"
    "gator/internal/rss"
	"context"
)

// handlerLogin handles the login command
func HandlerLogin(s *state.State, cmd command.Command) error {
    if len(cmd.Args) == 0 {
        return fmt.Errorf("login command requires a username")
    }

    err := s.Config.SetUser(cmd.Args[0])
    if err != nil {
        return err
    }

    fmt.Println("User set to", cmd.Args[0])
    return nil
}

func HandlerAgg(s *state.State, cmd command.Command) error {
    feedURL := "https://www.wagslane.dev/index.xml"
    feed, err := rss.FetchFeed(context.Background(), feedURL)
    if err != nil {
        return err
    }

    fmt.Printf("%+v\n", feed)

    return nil
}