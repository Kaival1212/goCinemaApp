package seat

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

func (s *Store) List(ctx context.Context, screenID int) ([]Seat, error) {
	seats := []Seat{}

	row, err := s.pool.Query(ctx, "SELECT id ,screen_id,row_label,seat_number FROM seats WHERE screen_id=$1", screenID)
	if err != nil {
		return nil, err
	}
	defer row.Close()

	for row.Next() {

		var seat Seat

		if err := row.Scan(&seat.ID, &seat.ScreenID, &seat.RowLabel, &seat.SeatNumber); err != nil {
			return nil, err
		}

		seats = append(seats, seat)

	}

	return seats, nil

}

