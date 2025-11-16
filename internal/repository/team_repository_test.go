package repository

import (
	"context"
	"database/sql"
	"errors"
	"testing"

	"github.com/DATA-DOG/go-sqlmock"
	domainerrors "github.com/aaanger/pr-review-service/internal/errors"
	"github.com/aaanger/pr-review-service/internal/models"
	"github.com/stretchr/testify/suite"
)

type TeamRepositorySuite struct {
	suite.Suite
	db   *sql.DB
	mock sqlmock.Sqlmock
	repo *TeamRepository
}

func (suite *TeamRepositorySuite) SetupTest() {
	var err error
	suite.db, suite.mock, err = sqlmock.New()
	suite.Require().NoError(err)
	suite.repo = NewTeamRepository(suite.db)
}

func TestTeamRepositorySuite(t *testing.T) {
	suite.Run(t, new(TeamRepositorySuite))
}

// ====================================================================================================================
func (suite *TeamRepositorySuite) TestRepository_CreateTeamSuccess() {
	team := &models.Team{
		Name: "team1",
		Members: []models.TeamMember{
			{ID: "u1", Username: "user1", IsActive: true},
		},
	}

	suite.mock.ExpectBegin()
	suite.mock.ExpectQuery("insert into teams").
		WithArgs(team.Name).
		WillReturnRows(sqlmock.NewRows([]string{"id"}).AddRow(1))
	suite.mock.ExpectExec("insert into users").
		WithArgs("u1", "user1", 1, true).
		WillReturnResult(sqlmock.NewResult(1, 1))
	suite.mock.ExpectCommit()

	res, err := suite.repo.CreateTeam(context.Background(), team)
	suite.NoError(err)
	suite.NotNil(res)
	suite.Equal(1, res.ID)
	suite.Equal("team1", res.Name)
	suite.Len(res.Members, 1)
	suite.Equal("u1", res.Members[0].ID)
}

func (suite *TeamRepositorySuite) TestRepository_CreateTeamFailureInsertTeam() {
	team := &models.Team{Name: "team1"}

	suite.mock.ExpectBegin()
	suite.mock.ExpectQuery("insert into teams").
		WithArgs(team.Name).
		WillReturnError(errors.New("insert error"))
	suite.mock.ExpectRollback()

	res, err := suite.repo.CreateTeam(context.Background(), team)
	suite.Error(err)
	suite.Nil(res)
}

// ====================================================================================================================
func (suite *TeamRepositorySuite) TestRepository_GetTeamSuccess() {
	teamName := "team1"

	suite.mock.ExpectQuery("select id, name from teams").
		WithArgs(teamName).
		WillReturnRows(sqlmock.NewRows([]string{"id", "name"}).AddRow(1, teamName))

	suite.mock.ExpectQuery("select id, username, is_active from users").
		WithArgs(1).
		WillReturnRows(sqlmock.NewRows([]string{"id", "username", "is_active"}).AddRow("u1", "user1", true))

	team, err := suite.repo.GetTeam(context.Background(), teamName)
	suite.NoError(err)
	suite.NotNil(team)
	suite.Equal(1, team.ID)
	suite.Equal(teamName, team.Name)
	suite.Len(team.Members, 1)
	suite.Equal("u1", team.Members[0].ID)
}

func (suite *TeamRepositorySuite) TestRepository_GetTeamNotFound() {
	teamName := "team1"

	suite.mock.ExpectQuery("select id, name from teams").
		WithArgs(teamName).
		WillReturnError(sql.ErrNoRows)

	team, err := suite.repo.GetTeam(context.Background(), teamName)
	suite.Nil(team)
	suite.ErrorIs(err, domainerrors.ErrTeamNotFound)
}

// ====================================================================================================================
func (suite *TeamRepositorySuite) TestRepository_CheckIfExistsTrue() {
	suite.mock.ExpectQuery("select exists\\(select 1 from teams where name = \\$1\\)").
		WithArgs("team1").
		WillReturnRows(sqlmock.NewRows([]string{"exists"}).AddRow(true))

	exists, err := suite.repo.CheckIfExists(context.Background(), "team1")
	suite.NoError(err)
	suite.True(exists)
}

func (suite *TeamRepositorySuite) TestRepository_CheckIfExistsFalse() {
	suite.mock.ExpectQuery("select exists\\(select 1 from teams where name = \\$1\\)").
		WithArgs("team1").
		WillReturnRows(sqlmock.NewRows([]string{"exists"}).AddRow(false))

	exists, err := suite.repo.CheckIfExists(context.Background(), "team1")
	suite.NoError(err)
	suite.False(exists)
}
