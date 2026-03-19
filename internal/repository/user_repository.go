package repository

import (
	"context"
	"fmt"

	"entorm-sample-proj/ent"
	"entorm-sample-proj/ent/user"
	"entorm-sample-proj/internal/dto"
)

func CreateUser(ctx context.Context, client *ent.Client, usr dto.UserDto) (*ent.User, error) {
	u, err := client.User.
		Create().
		SetID(usr.ID).
		SetAge(usr.Age).
		SetName(usr.Username).
		Save(ctx)
	if err != nil {
		return nil, fmt.Errorf("failed creating user: %w", err)
	}
	return u, nil
}

func QueryUser(ctx context.Context, client *ent.Client, name string) (*ent.User, error) {
	u, err := client.User.
		Query().
		Where(user.Name(name)).
		WithCars().
		// `Only` fails if no user found,
		// or more than 1 user returned.
		Only(ctx)
	if err != nil {
		return nil, fmt.Errorf("failed querying user: %w", err)
	}

	return u, nil
}
