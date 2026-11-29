-- +goose Up
CREATE TABLE
    posts (
        id UUID PRIMARY KEY DEFAULT gen_random_uuid (),
        name VARCHAR(255) UNIQUE NOT NULL,
        created_at TIMESTAMPTZ NOT NULL DEFAULT now (),
        updated_at TIMESTAMPTZ NOT NULL DEFAULT now (),
        title VARCHAR(255) NOT NULL,
        url TEXT UNIQUE NOT NULL,
        description VARCHAR(255),
        published_at TIMESTAMPTZ,
        feed_id UUID NOT NULL REFERENCES feeds(id)
    );

-- +goose Down
DROP TABLE posts;