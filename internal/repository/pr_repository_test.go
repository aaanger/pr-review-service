package repository

import (
	"context"
	"database/sql"
	"errors"
	"testing"
	"time"

	"github.com/DATA-DOG/go-sqlmock"
	domainerrors "github.com/aaanger/pr-review-service/internal/errors"
	"github.com/aaanger/pr-review-service/internal/models"
	"github.com/stretchr/testify/suite"
)

type PRRepositorySuite struct {
	suite.Suite
	db   *sql.DB
	mock sqlmock.Sqlmock
	repo *PRRepository
}

func (suite *PRRepositorySuite) SetupTest() {
	var err error
	suite.db, suite.mock, err = sqlmock.New()
	suite.Require().NoError(err)
	suite.repo = NewPRRepository(suite.db)
}

func TestPRRepositorySuite(t *testing.T) {
	suite.Run(t, new(PRRepositorySuite))
}

// ====================================================================================================================

func (suite *PRRepositorySuite) TestRepository_CreatePRSuccess() {
	pr := &models.PullRequest{
		ID:                "pr-1",
		Name:              "Add feature",
		AuthorID:          "u1",
		Status:            models.StatusOpen,
		AssignedReviewers: []string{"u2"},
	}

	suite.mock.ExpectBegin()
	suite.mock.ExpectExec("insert into pull_requests").
		WithArgs(pr.ID, pr.Name, pr.AuthorID, pr.Status).
		WillReturnResult(sqlmock.NewResult(1, 1))
	suite.mock.ExpectExec("insert into pull_request_reviewers").
		WithArgs(pr.ID, "u2").
		WillReturnResult(sqlmock.NewResult(1, 1))
	suite.mock.ExpectCommit()

	err := suite.repo.Create(context.Background(), pr)
	suite.NoError(err)
}

func (suite *PRRepositorySuite) TestRepository_CreatePRFailure() {
	pr := &models.PullRequest{
		ID:                "pr-1",
		Name:              "Add feature",
		AuthorID:          "u1",
		Status:            models.StatusOpen,
		AssignedReviewers: []string{"u2"},
	}

	suite.mock.ExpectBegin()
	suite.mock.ExpectExec("insert into pull_requests").
		WithArgs(pr.ID, pr.Name, pr.AuthorID, pr.Status).
		WillReturnError(errors.New("insert error"))
	suite.mock.ExpectRollback()

	err := suite.repo.Create(context.Background(), pr)
	suite.Error(err)
}

// ====================================================================================================================

func (suite *PRRepositorySuite) TestRepository_MergePRSuccess() {
	mergedAt := time.Now()
	suite.mock.ExpectQuery("update pull_requests set status = \\$1, merged_at = now\\(\\) where id = \\$2").
		WithArgs(models.StatusMerged, "pr-1").
		WillReturnRows(sqlmock.NewRows([]string{"merged_at"}).AddRow(mergedAt))

	t, err := suite.repo.Merge(context.Background(), "pr-1")
	suite.NoError(err)
	suite.Equal(mergedAt.Format(time.RFC3339), t.Format(time.RFC3339))
}

func (suite *PRRepositorySuite) TestRepository_MergePRFailure() {
	suite.mock.ExpectQuery("update pull_requests set status = \\$1, merged_at = now\\(\\) where id = \\$2").
		WithArgs(models.StatusMerged, "pr-1").
		WillReturnError(errors.New("merge error"))

	_, err := suite.repo.Merge(context.Background(), "pr-1")
	suite.Error(err)
}

// ====================================================================================================================

func (suite *PRRepositorySuite) TestRepository_GetByIDSuccess() {
	prID := "pr-1"
	prRows := sqlmock.NewRows([]string{"id", "name", "author_id", "status", "merged_at"}).
		AddRow(prID, "Add feature", "u1", models.StatusOpen, nil)
	suite.mock.ExpectQuery("select id, name, author_id, status, merged_at from pull_requests").
		WithArgs(prID).
		WillReturnRows(prRows)

	reviewerRows := sqlmock.NewRows([]string{"reviewer_id"}).AddRow("u2")
	suite.mock.ExpectQuery("select reviewer_id from pull_request_reviewers").
		WithArgs(prID).
		WillReturnRows(reviewerRows)

	pr, err := suite.repo.GetByID(context.Background(), prID)
	suite.NoError(err)
	suite.Equal(prID, pr.ID)
	suite.Len(pr.AssignedReviewers, 1)
	suite.Equal("u2", pr.AssignedReviewers[0])
}

func (suite *PRRepositorySuite) TestRepository_GetByIDNotFound() {
	prID := "pr-1"
	suite.mock.ExpectQuery("select id, name, author_id, status, merged_at from pull_requests").
		WithArgs(prID).
		WillReturnError(sql.ErrNoRows)

	pr, err := suite.repo.GetByID(context.Background(), prID)
	suite.Nil(pr)
	suite.ErrorIs(err, domainerrors.ErrPRNotFound)
}

// ====================================================================================================================

func (suite *PRRepositorySuite) TestRepository_CheckIfAuthorExistsSuccess() {
	authorID := "u1"
	suite.mock.ExpectQuery("select exists\\(select 1 from users where id = \\$1\\)").
		WithArgs(authorID).
		WillReturnRows(sqlmock.NewRows([]string{"exists"}).AddRow(true))

	exists, err := suite.repo.CheckIfAuthorExists(context.Background(), authorID)
	suite.NoError(err)
	suite.True(exists)
}

func (suite *PRRepositorySuite) TestRepository_CheckIfPRExistsSuccess() {
	prID := "pr-1"
	suite.mock.ExpectQuery("select exists\\(select 1 from pull_requests where id = \\$1\\)").
		WithArgs(prID).
		WillReturnRows(sqlmock.NewRows([]string{"exists"}).AddRow(true))

	exists, err := suite.repo.CheckIfPRExists(context.Background(), prID)
	suite.NoError(err)
	suite.True(exists)
}
