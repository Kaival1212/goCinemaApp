package booking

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

func (s *Store) Book(ctx context.Context, ShowId int, SeatId int, CustomerEmail string) (Booking, error) {

	const q = `
		INSERT INTO bookings (show_id, seat_id, customer_email, price_pence, status)
		VALUES ($1, $2, $3, $4, 'confirmed')
		RETURNING id, show_id, seat_id, customer_email, price_pence, status`

	row := s.pool.QueryRow(ctx, q, ShowId, SeatId, CustomerEmail, 1800)

	var booking Booking

	if err := row.Scan(&booking.ID, &booking.ShowID, &booking.SeatID, &booking.CustomerEmail, &booking.PricePence, &booking.Status); err != nil {
		return Booking{}, fmt.Errorf("scan booking: %w", err)
	}

	return booking, nil
}
