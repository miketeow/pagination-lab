-- +goose Up
CREATE TABLE books (
    id           UUID        PRIMARY KEY,
    books_name   TEXT        NOT NULL,
    rating       INTEGER     NOT NULL,
    published_at TIMESTAMPTZ NOT NULL,
    created_at   TIMESTAMPTZ NOT NULL
);

CREATE INDEX books_created_at_id_desc_idx
    ON books (created_at DESC, id DESC);

-- +goose Down
DROP TABLE books;
