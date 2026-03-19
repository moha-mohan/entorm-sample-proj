package main

import (
	"context"
	"log"

	_ "github.com/lib/pq"

	"entorm-sample-proj/ent"
	"entorm-sample-proj/internal/service"
)

func main() {
	client, err := ent.Open("postgres", "host=127.0.0.1 port=5432 user=postgres dbname=postgres password=postgres")
	if err != nil {
		log.Fatalf("failed opening connection to postgres: %v", err)
	}
	defer client.Close()

	// Run the auto-migration tool.
	if err := client.Schema.Create(context.Background()); err != nil {
		log.Fatalf("failed creating schema resources: %v", err)
	}

	// user
	service.CreateNewUser(context.Background(), client)
	usr := service.GetUser(context.Background(), client)

	// cars
	service.CreateCars(client)
	service.BindCars(client, usr)
	_ = service.GetUser(context.Background(), client)
	service.GetAllCars(usr)
	service.GetCarByModel(client, "MINI")
}
