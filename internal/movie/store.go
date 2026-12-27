package movie

import (
	"context"
	"fmt"

	"github.com/jackc/pgx/v5/pgxpool"
)

type Store struct {
	pool *pgxpool.Pool
}

func NewStore(pool *pgxpool.Pool) *Store {
	return &Store{pool: pool}
}

func (s *Store) List(ctx context.Context) ([]Movie, error) {

	rows, err := s.pool.Query(ctx, "SELECT id, title, price_pence FROM movies ORDER BY title")
	if err != nil {
		return nil, fmt.Errorf("query movies: %w", err)
	}
	defer rows.Close()

	movies := []Movie{}

	for rows.Next() {

		var movie Movie

		if err := rows.Scan(&movie.ID, &movie.Title, &movie.PricePence); err != nil {
			return nil, fmt.Errorf("scan movie: %w", err)
		}

		movies = append(movies, movie)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("rows error: %w", err)
	}

	return movies, nil
}
