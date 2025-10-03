-- +goose Up
-- +goose StatementBegin
CREATE TABLE users(
    id bigserial primary key,
    name text not null,
    email text not null UNIQUE,
    hashed_password text not null,
    created_at timestamp not null default now(),
    updated_at timestamp not null default now()
);

CREATE TABLE pages(
    id bigserial primary key,
    name text not null,
    user_id int REFERENCES users(id) ON DELETE CASCADE,
    created_at timestamp not null default now(),
    updated_at timestamp not null default now()
);

CREATE TABLE tasks(
    id bigserial primary key,
    body text not null,
    page_id bigint REFERENCES pages(id) ON DELETE CASCADE,
    is_done boolean not null default false,
    created_at timestamp not null default now(),
    updated_at timestamp not null default now()
);
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin

-- +goose StatementEnd
