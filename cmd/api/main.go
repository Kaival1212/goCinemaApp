package main

import (
	"context"
	"fmt"
	"log"
	"os"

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

	if err := conn.Ping(ctx); err != nil {
		log.Fatalf("Unable to ping database: %v\n", err)
	}

	log.Println("Successfully connected to the database!")

	movies, err := fetchMovies(ctx, conn)
	if err != nil {
		log.Printf("Error fetching movies: %v\n", err)
		return
	}

	log.Println("Movies fetched successfully:")
	for _, movie := range movies {
		log.Printf("%d: %s £%d.%02d", movie.ID, movie.Title, movie.PricePence/100, movie.PricePence%100)
	}
}

type Movie struct {
	ID         int
	Title      string
	PricePence int64
}

func fetchMovies(ctx context.Context, conn *pgxpool.Pool) ([]Movie, error) {

	rows, err := conn.Query(ctx, "SELECT id, title, price_pence FROM movies ORDER BY title")
	if err != nil {
		return nil, fmt.Errorf("Query failed: %v\n", err)
	}
	defer rows.Close()

	movies := []Movie{}

	for rows.Next() {

		var movie Movie

		if err := rows.Scan(&movie.ID, &movie.Title, &movie.PricePence); err != nil {
			return nil, fmt.Errorf("Failed to scan row: %v\n", err)
		}

		movies = append(movies, movie)
	}

	if err := rows.Err(); err != nil {
		return nil, err
	}

	return movies, nil
}
