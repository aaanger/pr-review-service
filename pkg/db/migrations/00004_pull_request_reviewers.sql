-- +goose Up
-- +goose StatementBegin
create table pull_request_reviewers (
    id serial primary key,
    pull_request_id text references pull_requests(id) on delete cascade,
    reviewer_id text references users(id) on delete cascade
);

create index idx_prr_pr on pull_request_reviewers(pull_request_id);
create index idx_prr_reviewer on pull_request_reviewers(reviewer_id);
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
drop table pull_request_reviewers;
-- +goose StatementEnd
