-- +goose Up
CREATE TABLE seats(
    id SERIAL PRIMARY KEY,
    screen_id INT NOT NULL REFERENCES screens(id),
    row_label VARCHAR(5) NOT NULL,
    seat_number INT NOT NULL check (seat_number > 0),

    UNIQUE(screen_id, row_label, seat_number)
);

-- +goose Down
DROP TABLE seats;