package main

import (
	"context"
	"log"
	"os"

	"cinema.kaival.co.uk/internal/movie"

	"github.com/jackc/pgx/v5/pgxpool"
)

func main() {

	ctx := context.Background()

	dbUrl := os.Getenv("DATABASE_URL")

	if dbUrl == "" {
		log.Fatal("DATABASE_URL is not set")
	}

	conn, err := pgxpool.New(ctx, dbUrl)

	if err != nil {
		log.Fatalf("Unable to connect to database: %v\n", err)
	}

	defer conn.Close()

	mStore := movie.NewStore(conn)

	if err := conn.Ping(ctx); err != nil {
		log.Fatalf("Unable to ping database: %v\n", err)
	}

	log.Println("Successfully connected to the database!")

	movies, err := mStore.List(ctx)
	if err != nil {
		log.Fatalf("Error fetching movies: %v\n", err)
	}

	log.Println("Movies fetched successfully:")
	for _, m := range movies {
		log.Printf("%d: %s £%d.%02d", m.ID, m.Title, m.PricePence/100, m.PricePence%100)
	}
}
