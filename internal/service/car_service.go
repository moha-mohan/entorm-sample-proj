package service

import (
	"context"
	"log"

	"entorm-sample-proj/ent"
	"entorm-sample-proj/internal/repository"
)

func CreateCars(client *ent.Client) {
	err := repository.CreateCars(context.Background(), client)
	if err != nil {
		log.Fatalln("Error: ", err)
	}
}

func GetAllCars(usr *ent.User) {
	cars, err := repository.QueryCars(context.Background(), usr)
	if err != nil {
		log.Fatalln("Error: ", err)
	}

	log.Println("All cars of user", usr, cars)
}

func GetCarByModel(client *ent.Client, model string) {
	carsByName, err := repository.QueryCarsByName(context.Background(), client, model)
	if err != nil {
		log.Fatalln("Error: ", err)
	}

	log.Println("Car by model", model, carsByName)
}

func BindCars(client *ent.Client, usr *ent.User) {
	ctx := context.Background()
	miniCar, err := repository.CreateCar(ctx, client, "MINI")
	if err != nil {
		log.Fatalln("Error: ", err)
	}

	err = repository.BindCarsToUser(ctx, []*ent.Car{miniCar}, usr)
	if err != nil {
		log.Fatalln("Error: ", err)
	}

	log.Println("Car bind success")
}
