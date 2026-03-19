package service

import (
	"context"
	"log"

	"github.com/google/uuid"

	"entorm-sample-proj/ent"
	"entorm-sample-proj/internal/dto"
	"entorm-sample-proj/internal/repository"
)

func CreateNewUser(ctx context.Context, client *ent.Client) {
	userDto := dto.UserDto{ID: uuid.New(), Username: "Moha", Age: 100}

	newUser, err := repository.CreateUser(ctx, client, userDto)
	if err != nil {
		log.Fatalln("Error: ", err)
	}

	log.Println("User created: ", newUser)
}

func GetUser(ctx context.Context, client *ent.Client) *ent.User {
	usr, err := repository.QueryUser(ctx, client, "Moha")
	if err != nil {
		log.Fatalln("Error: ", err)
	}

	log.Println("User retrieved: ", usr.String(), usr.Edges.Cars) // работать с сущностями ent в коде неудобно и скорее всего приведет к проблемам
	return usr
}
