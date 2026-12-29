package show

import (
	"context"

	"github.com/jackc/pgx/v5/pgxpool"
)

type Store struct {
	pool *pgxpool.Pool
}

func NewStore(pool *pgxpool.Pool) *Store {
	return &Store{pool: pool}
}

func (s *Store) List(ctx context.Context, movieID int) ([]Show, error) {

	shows := []Show{}

	row, err := s.pool.Query(ctx, "SELECT id, movie_id, screen_id, show_time FROM shows WHERE movie_id = $1", movieID)
	if err != nil {
		return nil, err
	}
	defer row.Close()

	for row.Next() {

		var show Show

		if err := row.Scan(&show.ID, &show.MovieID, &show.ScreenID, &show.ShowTime); err != nil {
			return nil, err
		}

		shows = append(shows, show)
	}

	if err := row.Err(); err != nil {
		return nil, err
	}

	return shows, nil
}
