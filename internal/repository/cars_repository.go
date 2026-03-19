package repository

import (
	"context"
	"fmt"
	"log"
	"time"

	"entorm-sample-proj/ent"
	"entorm-sample-proj/ent/car"
)

func CreateCar(ctx context.Context, client *ent.Client, model string) (*ent.Car, error) {
	newCar, err := client.Car.
		Create().
		SetModel(model).
		SetRegisteredAt(time.Now()).
		Save(ctx)
	if err != nil {
		return nil, fmt.Errorf("failed creating car: %w", err)
	}

	return newCar, nil
}

func CreateCars(ctx context.Context, client *ent.Client) error {
	// Create a new car with model "Tesla".
	tesla, err := client.Car.
		Create().
		SetModel("Tesla").
		SetRegisteredAt(time.Now()).
		Save(ctx)
	if err != nil {
		return fmt.Errorf("failed creating car: %w", err)
	}

	log.Println("Created car: ", tesla)

	// Create a new car with model "Ford".
	ford, err := client.Car.
		Create().
		SetModel("Ford").
		SetRegisteredAt(time.Now()).
		Save(ctx)
	if err != nil {
		return fmt.Errorf("failed creating car: %w", err)
	}

	log.Println("Created car: ", ford)

	return nil
}

func QueryCars(ctx context.Context, usr *ent.User) ([]*ent.Car, error) {
	cars, err := usr.QueryCars().All(ctx)
	if err != nil {
		return nil, fmt.Errorf("failed querying user cars: %w", err)
	}

	return cars, nil
}

func QueryCarsByName(ctx context.Context, client *ent.Client, model string) ([]*ent.Car, error) {
	carsByModel, err := client.Car.Query().
		Where(car.Model(model)).
		All(ctx)

	if err != nil {
		return nil, fmt.Errorf("failed querying user cars: %w", err)
	}
	return carsByModel, nil
}

func BindCarsToUser(ctx context.Context, cars []*ent.Car, usr *ent.User) error {
	user, err := usr.Update().AddCars(cars...).Save(ctx)
	if err != nil {
		return err
	}
	log.Println("Cars were bound to user: ", user)
	return nil
}
