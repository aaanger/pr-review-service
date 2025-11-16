package repository

import (
	"context"
	"database/sql"
	"errors"
	"github.com/DATA-DOG/go-sqlmock"
	domainerrors "github.com/aaanger/pr-review-service/internal/errors"
	"github.com/aaanger/pr-review-service/internal/models"
	"github.com/stretchr/testify/suite"
	"testing"
)

type UserRepositorySuite struct {
	suite.Suite
	db   *sql.DB
	mock sqlmock.Sqlmock
	repo *UserRepository
}

func (suite *UserRepositorySuite) SetupTest() {
	var err error
	suite.db, suite.mock, err = sqlmock.New()
	suite.Require().NoError(err)
	suite.repo = NewUserRepository(suite.db)
}

func TestUserRepositorySuite(t *testing.T) {
	suite.Run(t, new(UserRepositorySuite))
}

// ====================================================================================================================
func (suite *UserRepositorySuite) TestRepository_SetIsActiveSuccess() {
	req := &models.SetIsActiveReq{ID: "u1", IsActive: true}

	suite.mock.ExpectQuery(`update users set is_active = \$1 where id = \$2`).
		WithArgs(req.IsActive, req.ID).
		WillReturnRows(sqlmock.NewRows([]string{"id", "username", "team_id", "is_active"}).
			AddRow("u1", "user1", "t1", true))

	suite.mock.ExpectQuery(`select name from teams where id = \$1`).
		WithArgs("t1").
		WillReturnRows(sqlmock.NewRows([]string{"name"}).AddRow("Team A"))

	user, err := suite.repo.SetIsActive(context.Background(), req)
	suite.NoError(err)
	suite.NotNil(user)
	suite.Equal("u1", user.ID)
	suite.Equal("user1", user.Username)
	suite.Equal("Team A", user.TeamName)
	suite.True(user.IsActive)
}

func (suite *UserRepositorySuite) TestRepository_SetIsActiveUserNotFound() {
	req := &models.SetIsActiveReq{ID: "u1", IsActive: true}

	suite.mock.ExpectQuery(`update users set is_active = \$1 where id = \$2`).
		WithArgs(req.IsActive, req.ID).
		WillReturnError(sql.ErrNoRows)

	user, err := suite.repo.SetIsActive(context.Background(), req)
	suite.Nil(user)
	suite.ErrorIs(err, domainerrors.ErrUserNotFound)
}

// ====================================================================================================================
func (suite *UserRepositorySuite) TestRepository_GetReviewsSuccess() {
	userID := "u2"

	suite.mock.ExpectQuery(`select distinct p.id, p.name, p.author_id, p.status from pull_requests p`).
		WithArgs(userID).
		WillReturnRows(sqlmock.NewRows([]string{"id", "name", "author_id", "status"}).
			AddRow("pr-1001", "Add search", "u1", "OPEN"))

	prs, err := suite.repo.GetReviews(context.Background(), userID)
	suite.NoError(err)
	suite.Len(prs, 1)
	suite.Equal("pr-1001", prs[0].ID)
	suite.Equal("Add search", prs[0].Name)
	suite.Equal("u1", prs[0].AuthorID)
	suite.Equal("OPEN", prs[0].Status)
}

func (suite *UserRepositorySuite) TestRepository_GetReviewsFailure() {
	userID := "u2"

	suite.mock.ExpectQuery(`select distinct p.id, p.name, p.author_id, p.status from pull_requests p`).
		WithArgs(userID).
		WillReturnError(errors.New("db error"))

	prs, err := suite.repo.GetReviews(context.Background(), userID)
	suite.Nil(prs)
	suite.Error(err)
}
