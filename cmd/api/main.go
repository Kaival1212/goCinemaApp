package main

import (
	"context"
	"encoding/json"
	"log"
	"net/http"
	"os"
	"strconv"
	"time"

	"cinema.kaival.co.uk/docs"
	"cinema.kaival.co.uk/internal/database"
	"cinema.kaival.co.uk/internal/movie"
	"cinema.kaival.co.uk/internal/seat"
	"cinema.kaival.co.uk/internal/show"
	"cinema.kaival.co.uk/internal/booking"

	"github.com/joho/godotenv"
)

func main() {
	godotenv.Load()

	ctx := context.Background()

	dbUrl := os.Getenv("DATABASE_URL")

	if dbUrl == "" {
		log.Fatal("DATABASE_URL is not set")
	}

	pool, err := database.Open(ctx, dbUrl)

	if err != nil {
		log.Fatalf("Unable to connect to database: %v\n", err)
	}

	defer pool.Close()

	mStore := movie.NewStore(pool)
	sStore := show.NewStore(pool)
	seatStore := seat.NewStore(pool)
	bookingStore := booking.NewStore(pool)

	mux := http.NewServeMux()

	mux.HandleFunc("GET /health", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		json.NewEncoder(w).Encode("ok , all good for now")
	})

	mux.HandleFunc("GET /movies/{id}/shows", func(w http.ResponseWriter, r *http.Request) {

		movieID, err := strconv.Atoi(r.PathValue("id"))
		if err != nil {
			log.Printf("Error parsing movie ID: %v ", err)
			http.Error(w, "invalid movie ID", http.StatusBadRequest)
			return
		}

		shows, err := sStore.List(r.Context(), movieID)
		if err != nil {
			log.Printf("Error list shows: %v ", err)
			http.Error(w, "could not load shows", http.StatusInternalServerError)
			return
		}

		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		json.NewEncoder(w).Encode(shows)
	})

	mux.HandleFunc("GET /shows/{id}/seats", func(w http.ResponseWriter, r *http.Request) {

		showID, err := strconv.Atoi(r.PathValue("id"))
		if err != nil {
			log.Printf("Error parsing show ID: %v ", err)
			http.Error(w, "invalid show ID", http.StatusBadRequest)
			return
		}

		seats, err := seatStore.List(r.Context(), showID)
		if err != nil {
			log.Printf("Error list seats: %v ", err)
			http.Error(w, "could not load seats", http.StatusInternalServerError)
			return
		}

		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		json.NewEncoder(w).Encode(seats)
	})

	mux.HandleFunc("POST /book" , func(w http.ResponseWriter , r *http.Request){
		showID, err := strconv.Atoi(r.FormValue("show_id"))
		if err != nil {
			log.Printf("Error parsing show ID: %v ", err)
			http.Error(w, "invalid show ID", http.StatusBadRequest)
			return
		}
		seatID, err := strconv.Atoi(r.FormValue("seat_id"))
		if err != nil {
			log.Printf("Error parsing seat ID: %v ", err)
			http.Error(w, "invalid seat ID", http.StatusBadRequest)
			return
		}

		booking,err := bookingStore.Book(ctx,showID,seatID, "kaival225@gmail.com")
		if err != nil {
			log.Printf("Error booking seat: %v ", err)
			http.Error(w, "could not book seat", http.StatusInternalServerError)
			return
		}

		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		json.NewEncoder(w).Encode(booking)		

	})

	mux.HandleFunc("GET /movies", func(w http.ResponseWriter, r *http.Request) {
		movies, err := mStore.List(r.Context())

		if err != nil {
			log.Printf("Error list movies: %v ", err)
			http.Error(w, "could not load movies", http.StatusInternalServerError)
			return
		}

		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		json.NewEncoder(w).Encode(movies)

	})

	mux.Handle("GET /", http.FileServerFS(docs.Files))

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
