package repository

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	domainerrors "github.com/aaanger/pr-review-service/internal/errors"
	"github.com/aaanger/pr-review-service/internal/models"
	"time"
)

//go:generate mockery --name=IPRRepository

type IPRRepository interface {
	Create(ctx context.Context, pr *models.PullRequest) error
	Merge(ctx context.Context, id string) (time.Time, error)
	ReassignReviewer(ctx context.Context, prID, oldReviewerID, newReviewerID string) error
	GetByID(ctx context.Context, id string) (*models.PullRequest, error)
	CheckIfAuthorExists(ctx context.Context, id string) (bool, error)
	CheckIfPRExists(ctx context.Context, id string) (bool, error)
}

type PRRepository struct {
	db *sql.DB
}

func NewPRRepository(db *sql.DB) *PRRepository {
	return &PRRepository{
		db: db,
	}
}

func (r *PRRepository) Create(ctx context.Context, pr *models.PullRequest) error {
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("pull request repository: %w", err)
	}

	_, err = tx.ExecContext(ctx, `insert into pull_requests (id, name, author_id, status) values($1, $2, $3, $4);`, pr.ID, pr.Name, pr.AuthorID, pr.Status)
	if err != nil {
		tx.Rollback()
		return fmt.Errorf("pull request repository: %w", err)
	}

	for _, reviewer := range pr.AssignedReviewers {
		_, err = tx.ExecContext(ctx, `insert into pull_request_reviewers (pull_request_id, reviewer_id) values($1, $2);`, pr.ID, reviewer)
		if err != nil {
			tx.Rollback()
			return fmt.Errorf("pull request repository: %w", err)
		}
	}

	err = tx.Commit()
	if err != nil {
		return fmt.Errorf("pull request repository: %w", err)
	}

	return nil
}

func (r *PRRepository) Merge(ctx context.Context, id string) (time.Time, error) {
	var mergedAt time.Time
	row := r.db.QueryRowContext(ctx, `update pull_requests set status = $1, merged_at = now() where id = $2
											returning  merged_at;`, models.StatusMerged, id)
	err := row.Scan(&mergedAt)
	if err != nil {
		return time.Time{}, fmt.Errorf("pull request repository: %w", err)
	}
	return mergedAt, nil
}

func (r *PRRepository) ReassignReviewer(ctx context.Context, prID, oldReviewerID, newReviewerID string) error {
	_, err := r.db.ExecContext(ctx, `update pull_request_reviewers set reviewer_id = $1 where pull_request_id = $2 and reviewer_id = $3;`, newReviewerID, prID, oldReviewerID)
	if err != nil {
		return fmt.Errorf("pull request repository: %w", err)
	}
	return nil
}

func (r *PRRepository) GetByID(ctx context.Context, id string) (*models.PullRequest, error) {
	var pr models.PullRequest
	var mergedAt sql.NullTime
	row := r.db.QueryRowContext(ctx, `select id, name, author_id, status, merged_at from pull_requests where id = $1;`, id)
	err := row.Scan(&pr.ID, &pr.Name, &pr.AuthorID, &pr.Status, &mergedAt)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, domainerrors.ErrPRNotFound
	}
	if err != nil {
		return nil, fmt.Errorf("pull request repository: %w", err)
	}
	if mergedAt.Valid {
		pr.MergedAt = mergedAt.Time
	}

	rows, err := r.db.QueryContext(ctx, `select reviewer_id from pull_request_reviewers where pull_request_id = $1;`, id)
	if err != nil {
		return nil, fmt.Errorf("pull request repository: %w", err)
	}
	defer rows.Close()

	var reviewers []string
	for rows.Next() {
		var reviewer string

		err := rows.Scan(&reviewer)
		if err != nil {
			return nil, fmt.Errorf("pull request repository: %w", err)
		}

		reviewers = append(reviewers, reviewer)
	}

	pr.AssignedReviewers = reviewers

	return &pr, nil
}

func (r *PRRepository) CheckIfAuthorExists(ctx context.Context, id string) (bool, error) {
	var exists bool
	row := r.db.QueryRowContext(ctx, `select exists(select 1 from users where id = $1)`, id)
	if err := row.Scan(&exists); err != nil {
		return false, fmt.Errorf("pull request repository: %w", err)
	}

	return exists, nil
}

func (r *PRRepository) CheckIfPRExists(ctx context.Context, id string) (bool, error) {
	var exists bool
	row := r.db.QueryRowContext(ctx, `select exists(select 1 from pull_requests where id = $1)`, id)
	if err := row.Scan(&exists); err != nil {
		return false, fmt.Errorf("pull request repository: %w", err)
	}

	return exists, nil
}
