-- +goose Up
CREATE TABLE shows(
    id SERIAL PRIMARY KEY,
    movie_id INT NOT NULL REFERENCES movies(id),
    screen_id INT NOT NULL REFERENCES screens(id),
    show_time timestamptz NOT NULL,
    created_at timestamptz NOT NULL DEFAULT NOW(),
    updated_at timestamptz NOT NULL DEFAULT NOW(),

    UNIQUE(screen_id, show_time)
);

-- +goose Down
DROP TABLE shows;
