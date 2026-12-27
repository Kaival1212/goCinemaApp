-- +goose Up
CREATE TABLE bookings(
    id SERIAL PRIMARY KEY,
    show_id INT NOT NULL references shows(id),
    seat_id INT NOT null references seats(id),
    customer_email text not null,
    price_pence INT not null check (price_pence >=0),
    status text not null check (status in ('confirmed', 'cancelled')),
    created_at timestamptz NOT NULL DEFAULT NOW(),
    updated_at timestamptz NOT NULL DEFAULT NOW()
);

create unique index one_active_booking_per_seat_per_show
on bookings (show_id, seat_id)
where status <> 'cancelled';

-- +goose Down
DROP TABLE bookings;
