-- +goose Up
CREATE TABLE movies (
    id SERIAL PRIMARY KEY,
    title VARCHAR(255) NOT NULL,
    release_year INT NOT NULL,
    genre VARCHAR(100),
    duration_minutes INTEGER NOT NULL CHECK (duration_minutes > 0),
    price_pence INT NOT NULL CHECK (price_pence >= 0),
    created_at timestamptz NOT NULL DEFAULT NOW(),
    updated_at timestamptz NOT NULL DEFAULT NOW()
);

-- +goose Down
DROP TABLE movies;
