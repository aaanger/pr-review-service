package service

import (
	"context"
	"errors"
	"testing"

	"github.com/aaanger/pr-review-service/internal/models"
	"github.com/aaanger/pr-review-service/internal/repository/mocks"
	"github.com/stretchr/testify/suite"
)

type UserServiceSuite struct {
	suite.Suite
	repo    *mocks.IUserRepository
	service *UserService
}

func (suite *UserServiceSuite) SetupTest() {
	suite.repo = mocks.NewIUserRepository(suite.T())
	suite.service = NewUserService(suite.repo)
}

func TestUserServiceSuite(t *testing.T) {
	suite.Run(t, new(UserServiceSuite))
}

// ====================================================================================================================
func (suite *UserServiceSuite) TestService_SetIsActiveSuccess() {
	req := &models.SetIsActiveReq{
		ID: "u1", IsActive: true,
	}
	res := &models.UserRes{
		ID: "u1", IsActive: true,
	}

	suite.repo.On("SetIsActive", context.Background(), req).Return(res, nil)

	userRes, err := suite.service.SetIsActive(context.Background(), req)

	suite.NotNil(userRes)
	suite.Nil(err)
	suite.Equal("u1", userRes.ID)
	suite.True(userRes.IsActive)
}

func (suite *UserServiceSuite) TestService_SetIsActiveError() {
	req := &models.SetIsActiveReq{
		ID: "u1", IsActive: true,
	}

	suite.repo.On("SetIsActive", context.Background(), req).Return(nil, errors.New("user repository"))

	userRes, err := suite.service.SetIsActive(context.Background(), req)

	suite.Nil(userRes)
	suite.NotNil(err)
}

// ====================================================================================================================
func (suite *UserServiceSuite) TestService_GetReviewsSuccess() {
	userID := "u1"
	reviews := []models.PullRequestShort{
		{
			ID: "pr-1001", Name: "PR 1",
		},
		{
			ID: "pr-1002", Name: "PR 2",
		},
	}

	suite.repo.On("GetReviews", context.Background(), userID).Return(reviews, nil)

	res, err := suite.service.GetReviews(context.Background(), userID)

	suite.NotNil(res)
	suite.Nil(err)
	suite.Len(res, 2)
	suite.Equal("pr-1001", res[0].ID)
	suite.Equal("PR 1", res[0].Name)
}

func (suite *UserServiceSuite) TestService_GetReviewsError() {
	userID := "u1"

	suite.repo.On("GetReviews", context.Background(), userID).Return(nil, errors.New("user repository"))

	res, err := suite.service.GetReviews(context.Background(), userID)

	suite.Nil(res)
	suite.NotNil(err)
}
