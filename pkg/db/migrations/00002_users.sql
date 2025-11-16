-- +goose Up
-- +goose StatementBegin
create table users (
    id text primary key,
    username text not null,
    team_id int references teams(id) on delete cascade,
    is_active boolean not null
);

create index idx_users_team_active on users(team_id, is_active);
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
drop table users;
-- +goose StatementEnd
