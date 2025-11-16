package repository

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	domainerrors "github.com/aaanger/pr-review-service/internal/errors"
	"github.com/aaanger/pr-review-service/internal/models"
)

//go:generate mockery --name=ITeamRepository

type ITeamRepository interface {
	CreateTeam(ctx context.Context, team *models.Team) (*models.Team, error)
	GetTeam(ctx context.Context, name string) (*models.Team, error)
	CheckIfExists(ctx context.Context, name string) (bool, error)
}

type TeamRepository struct {
	db *sql.DB
}

func NewTeamRepository(db *sql.DB) *TeamRepository {
	return &TeamRepository{
		db: db,
	}
}

func (r *TeamRepository) CreateTeam(ctx context.Context, team *models.Team) (*models.Team, error) {
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return nil, fmt.Errorf("team repository: %w", err)
	}

	row := tx.QueryRowContext(ctx, `insert into teams (name) values($1) returning id;`, team.Name)
	if err := row.Scan(&team.ID); err != nil {
		tx.Rollback()
		return nil, fmt.Errorf("team repository: %w", err)
	}

	for _, member := range team.Members {
		_, err = tx.ExecContext(ctx, `insert into users (id, username, team_id, is_active) values($1, $2, $3, $4)
											on conflict (id) do update set 
											username = excluded.username, 
											team_id = excluded.team_id, 
											is_active = excluded.is_active;`,
			member.ID, member.Username, team.ID, member.IsActive)
		if err != nil {
			tx.Rollback()
			return nil, fmt.Errorf("team repository: %w", err)
		}
	}

	if err := tx.Commit(); err != nil {
		return nil, fmt.Errorf("team repository: %w", err)
	}
	return team, nil
}

func (r *TeamRepository) GetTeam(ctx context.Context, name string) (*models.Team, error) {
	var team models.Team

	row := r.db.QueryRowContext(ctx, `select id, name from teams where name = $1;`, name)
	err := row.Scan(&team.ID, &team.Name)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, domainerrors.ErrTeamNotFound
	}
	if err != nil {
		return nil, fmt.Errorf("team repository: %w", err)
	}

	rows, err := r.db.QueryContext(ctx, `select id, username, is_active from users where team_id = $1;`, team.ID)
	if err != nil {
		return nil, fmt.Errorf("team repository: %w", err)
	}
	defer rows.Close()

	var members []models.TeamMember

	for rows.Next() {
		var member models.TeamMember

		err := rows.Scan(&member.ID, &member.Username, &member.IsActive)
		if err != nil {
			return nil, fmt.Errorf("team repository: %w", err)
		}

		members = append(members, member)
	}

	team.Members = members

	return &team, nil
}

func (r *TeamRepository) CheckIfExists(ctx context.Context, name string) (bool, error) {
	var exists bool
	row := r.db.QueryRowContext(ctx, `select exists(select 1 from teams where name = $1)`, name)
	if err := row.Scan(&exists); err != nil {
		return false, fmt.Errorf("team repository: %w", err)
	}

	return exists, nil
}
