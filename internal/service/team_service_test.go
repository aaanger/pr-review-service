package service

import (
	"context"
	"errors"
	"testing"

	domainerrors "github.com/aaanger/pr-review-service/internal/errors"
	"github.com/aaanger/pr-review-service/internal/models"
	"github.com/aaanger/pr-review-service/internal/repository/mocks"
	"github.com/stretchr/testify/suite"
)

type TeamServiceSuite struct {
	suite.Suite
	repo    *mocks.ITeamRepository
	service *TeamService
}

func (suite *TeamServiceSuite) SetupTest() {
	suite.repo = mocks.NewITeamRepository(suite.T())
	suite.service = NewTeamService(suite.repo)
}

func TestTeamServiceSuite(t *testing.T) {
	suite.Run(t, new(TeamServiceSuite))
}

// ====================================================================================================================
func (suite *TeamServiceSuite) TestService_CreateTeamSuccess() {
	team := &models.Team{Name: "team1"}

	suite.repo.On("CheckIfExists", context.Background(), "team1").Return(false, nil)
	suite.repo.On("CreateTeam", context.Background(), team).Return(team, nil)

	res, err := suite.service.CreateTeam(context.Background(), team)

	suite.NotNil(res)
	suite.Nil(err)
	suite.Equal("team1", res.Name)
}

func (suite *TeamServiceSuite) TestService_CreateTeamAlreadyExists() {
	team := &models.Team{Name: "team1"}

	suite.repo.On("CheckIfExists", context.Background(), "team1").Return(true, nil)

	res, err := suite.service.CreateTeam(context.Background(), team)

	suite.Nil(res)
	suite.Equal(domainerrors.ErrTeamExists, err)
}

func (suite *TeamServiceSuite) TestService_CreateTeamCheckExistsError() {
	team := &models.Team{Name: "team1"}

	suite.repo.On("CheckIfExists", context.Background(), "team1").Return(false, errors.New("team repository"))

	res, err := suite.service.CreateTeam(context.Background(), team)

	suite.Nil(res)
	suite.NotNil(err)
}

// ====================================================================================================================
func (suite *TeamServiceSuite) TestService_GetTeamSuccess() {
	team := &models.Team{Name: "team1"}

	suite.repo.On("GetTeam", context.Background(), "team1").Return(team, nil)

	res, err := suite.service.GetTeam(context.Background(), "team1")

	suite.NotNil(res)
	suite.Nil(err)
	suite.Equal("team1", res.Name)
}

func (suite *TeamServiceSuite) TestService_GetTeamError() {
	suite.repo.On("GetTeam", context.Background(), "team1").Return(nil, errors.New("team repository"))

	res, err := suite.service.GetTeam(context.Background(), "team1")

	suite.Nil(res)
	suite.NotNil(err)
}
