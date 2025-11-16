-- +goose Up
-- +goose StatementBegin
create table teams (
    id serial primary key,
    name text not null unique
);

create index idx_team_name on teams(name);
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
drop table teams;
-- +goose StatementEnd
