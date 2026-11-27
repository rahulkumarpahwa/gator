package main

import (
	"context"

	"github.com/rahulkumarpahwa/gator/internal/database"
)

func (st *state) middlewareLoggedIn(handler func(s *state, cmd command, user database.User) error) func(*state, command) error {

	return func(s *state, c command) error {
		getUser, err := st.db.GetUser(context.Background(), st.Config.CurrentUserName)
		if err != nil {
			return err
		}

		user := database.User{
			ID:        getUser.ID,
			CreatedAt: getUser.CreatedAt,
			UpdatedAt: getUser.UpdatedAt,
			Name:      getUser.Name,
		}

		return handler(s, c, user)
	}
}
