package middleware

import (
    "gator/internal/command"
    "gator/internal/database"
    "gator/internal/state"
)

func middlewareLoggedIn(handler func(s *state.State, cmd command.Command, user database.User) error) func(*state.State, command.Command) error {
    return func(s *state.State, cmd command.Command) error {
        if s.Config.CurrentUserName == "" {
            return fmt.Errorf("you must be logged in to perform this action")
        }

        user, err := database.GetUser(s.Config.CurrentUserName)
        if err != nil {
            return err
        }

        return handler(s, cmd, user)
    }
}