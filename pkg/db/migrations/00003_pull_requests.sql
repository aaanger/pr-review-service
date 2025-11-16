-- +goose Up
-- +goose StatementBegin
create table pull_requests (
    id text primary key,
    name text not null,
    author_id text references users(id),
    status text not null,
    need_more_reviewers boolean,
    created_at timestamp default now(),
    merged_at timestamp
);
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
drop table pull_requests;
-- +goose StatementEnd
