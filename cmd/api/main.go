package main

import (
	"context"
	"fmt"
	"log"
	"net/http"
	"os"
	"time"

	"cinema.kaival.co.uk/internal/database"
	"cinema.kaival.co.uk/internal/movie"
)

func main() {

	ctx := context.Background()

	dbUrl := os.Getenv("DATABASE_URL")

	if dbUrl == "" {
		log.Fatal("DATABASE_URL is not set")
	}

	conn, err := database.Open(ctx, dbUrl)

	if err != nil {
		log.Fatalf("Unable to connect to database: %v\n", err)
	}

	defer conn.Close()

	mStore := movie.NewStore(conn)
	_ = mStore

	mux := http.NewServeMux()

	mux.HandleFunc("GET /health", func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprintln(w, "ok")
	})

	mux.HandleFunc("GET /{$}", func(w http.ResponseWriter, r *http.Request) {
		movies, err := mStore.List(r.Context())

		if err != nil {
			log.Printf("Error list movies: %v ", err)
			http.Error(w, "could not load movies", http.StatusInternalServerError)
			return
		}

		for _, m := range movies {
			fmt.Fprintln(w, m.Title)
		}

	})

	srv := &http.Server{
		Addr:              ":8000",
		Handler:           mux,
		ReadHeaderTimeout: 5 * time.Second,
	}

	log.Println("listening on http://localhost:8000")
	if err := srv.ListenAndServe(); err != nil {
		log.Fatalf("server: %v", err)
	}
}
