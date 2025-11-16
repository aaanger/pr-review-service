package repository

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	domainerrors "github.com/aaanger/pr-review-service/internal/errors"
	"github.com/aaanger/pr-review-service/internal/models"
	"strings"
)

//go:generate mockery --name=IUserRepository

type IUserRepository interface {
	SetIsActive(ctx context.Context, req *models.SetIsActiveReq) (*models.UserRes, error)
	GetReviews(ctx context.Context, userID string) ([]models.PullRequestShort, error)
	GetTeamIDByUserID(ctx context.Context, id string) (string, error)
	GetRandomActiveTeamMembers(ctx context.Context, teamID, authorID string, count int) ([]string, error)
	GetRandomActiveReviewer(ctx context.Context, teamID, authorID string, currentReviewers []string) (string, error)
	CheckIfReviewer(ctx context.Context, prID, reviewerID string) (bool, error)
}

type UserRepository struct {
	db *sql.DB
}

func NewUserRepository(db *sql.DB) *UserRepository {
	return &UserRepository{
		db: db,
	}
}

func (r *UserRepository) SetIsActive(ctx context.Context, req *models.SetIsActiveReq) (*models.UserRes, error) {
	var user models.UserRes

	row := r.db.QueryRowContext(ctx, `update users set is_active = $1 where id = $2
											returning id, username, team_id, is_active`,
		req.IsActive, req.ID)
	var teamID string
	err := row.Scan(&user.ID, &user.Username, &teamID, &user.IsActive)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, domainerrors.ErrUserNotFound
	}
	if err != nil {
		return nil, fmt.Errorf("users repository: %w", err)
	}

	row = r.db.QueryRowContext(ctx, `select name from teams where id = $1;`, teamID)
	err = row.Scan(&user.TeamName)
	if err != nil {
		return nil, fmt.Errorf("users repository: %w", err)
	}

	return &user, nil
}

func (r *UserRepository) GetReviews(ctx context.Context, userID string) ([]models.PullRequestShort, error) {
	rows, err := r.db.QueryContext(ctx, `select distinct p.id, p.name, p.author_id, p.status from pull_requests p
												join pull_request_reviewers r on p.id = r.pull_request_id
												where r.reviewer_id = $1;
												`, userID)
	if err != nil {
		return nil, fmt.Errorf("users repository: %w", err)
	}
	defer rows.Close()

	var prs []models.PullRequestShort
	for rows.Next() {
		var pr models.PullRequestShort
		err := rows.Scan(&pr.ID, &pr.Name, &pr.AuthorID, &pr.Status)
		if err != nil {
			return nil, fmt.Errorf("users repository: %w", err)
		}
		prs = append(prs, pr)
	}

	return prs, nil
}

func (r *UserRepository) GetTeamIDByUserID(ctx context.Context, id string) (string, error) {
	var teamID string

	row := r.db.QueryRowContext(ctx, `select team_id from users where id = $1;`, id)
	err := row.Scan(&teamID)
	if errors.Is(err, sql.ErrNoRows) {
		return "", domainerrors.ErrUserNotFound
	}
	if err != nil {
		return "", fmt.Errorf("user repository: %w", err)
	}

	return teamID, nil
}

func (r *UserRepository) GetRandomActiveTeamMembers(ctx context.Context, teamID, authorID string, count int) ([]string, error) {
	rows, err := r.db.QueryContext(ctx, `select id from users where team_id = $1 and is_active = true and id != $2 order by random() limit $3;`, teamID, authorID, count)
	if err != nil {
		return nil, fmt.Errorf("user repository: %w", err)
	}
	defer rows.Close()

	var userIDs []string

	for rows.Next() {
		var userID string
		err := rows.Scan(&userID)
		if err != nil {
			return nil, fmt.Errorf("user repository: %w", err)
		}
		userIDs = append(userIDs, userID)
	}

	return userIDs, nil
}

func (r *UserRepository) GetRandomActiveReviewer(ctx context.Context, teamID, authorID string, currentReviewers []string) (string, error) {
	keys := make([]string, 0, len(currentReviewers))
	args := []interface{}{teamID, authorID}

	for i, reviewer := range currentReviewers {
		keys = append(keys, fmt.Sprintf("$%d", i+3))
		args = append(args, reviewer)
	}

	query := fmt.Sprintf(`select id from users where team_id = $1 and id != $2 and id not in (%s) and is_active = true order by random() limit 1;`,
		strings.Join(keys, ","))

	var id string
	row := r.db.QueryRowContext(ctx, query, args...)
	err := row.Scan(&id)
	if errors.Is(err, sql.ErrNoRows) {
		return "", domainerrors.ErrNoCandidate
	}
	if err != nil {
		return "", fmt.Errorf("user repository: %w", err)
	}

	return id, nil
}

func (r *UserRepository) CheckIfReviewer(ctx context.Context, prID, reviewerID string) (bool, error) {
	var ok bool

	row := r.db.QueryRowContext(ctx, `select exists(select 1 from pull_request_reviewers where pull_request_id = $1 and reviewer_id = $2);`, prID, reviewerID)
	err := row.Scan(&ok)
	if err != nil {
		return false, fmt.Errorf("user repository: %w", err)
	}

	return ok, nil
}
