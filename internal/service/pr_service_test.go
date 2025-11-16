package service

import (
	"context"
	"github.com/stretchr/testify/mock"
	"testing"
	"time"

	domainerrors "github.com/aaanger/pr-review-service/internal/errors"
	"github.com/aaanger/pr-review-service/internal/models"
	"github.com/aaanger/pr-review-service/internal/repository/mocks"
	"github.com/stretchr/testify/suite"
)

type PRServiceSuite struct {
	suite.Suite
	prRepo   *mocks.IPRRepository
	userRepo *mocks.IUserRepository
	service  *PRService
}

func (suite *PRServiceSuite) SetupTest() {
	suite.prRepo = mocks.NewIPRRepository(suite.T())
	suite.userRepo = mocks.NewIUserRepository(suite.T())
	suite.service = NewPRService(suite.prRepo, suite.userRepo)
}

func TestPRServiceSuite(t *testing.T) {
	suite.Run(t, new(PRServiceSuite))
}

// ====================================================================================================================
func (suite *PRServiceSuite) TestService_CreateSuccess() {
	req := &models.CreatePullRequest{
		ID:       "pr-1001",
		Name:     "Test PR",
		AuthorID: "u1",
	}

	suite.prRepo.On("CheckIfPRExists", context.Background(), "pr-1001").Return(false, nil)
	suite.userRepo.On("GetTeamIDByUserID", context.Background(), "u1").Return("team1", nil)
	suite.userRepo.On("GetRandomActiveTeamMembers", context.Background(), "team1", "u1", 2).Return([]string{"u2", "u3"}, nil)
	suite.prRepo.On("Create", context.Background(), mock.Anything).Return(nil)

	pr, err := suite.service.Create(context.Background(), req)

	suite.NotNil(pr)
	suite.Nil(err)
	suite.Equal(models.StatusOpen, pr.Status)
	suite.Equal([]string{"u2", "u3"}, pr.AssignedReviewers)
}

func (suite *PRServiceSuite) TestService_CreatePRAlreadyExists() {
	req := &models.CreatePullRequest{ID: "pr-1001"}
	suite.prRepo.On("CheckIfPRExists", context.Background(), "pr-1001").Return(true, nil)

	pr, err := suite.service.Create(context.Background(), req)

	suite.Nil(pr)
	suite.Equal(domainerrors.ErrPRExists, err)
}

func (suite *PRServiceSuite) TestService_CreateAuthorNotFound() {
	req := &models.CreatePullRequest{ID: "pr-1001", AuthorID: "u1"}
	suite.prRepo.On("CheckIfPRExists", context.Background(), "pr-1001").Return(false, nil)
	suite.userRepo.On("GetTeamIDByUserID", context.Background(), "u1").Return("", domainerrors.ErrUserNotFound)

	pr, err := suite.service.Create(context.Background(), req)

	suite.Nil(pr)
	suite.Equal(domainerrors.ErrAuthorNotFound, err)
}

// ====================================================================================================================
func (suite *PRServiceSuite) TestService_MergeSuccess() {
	pr := &models.PullRequest{
		ID:                "pr-1001",
		Name:              "Test PR",
		AuthorID:          "u1",
		Status:            models.StatusOpen,
		AssignedReviewers: []string{"u2"},
	}
	suite.prRepo.On("GetByID", context.Background(), "pr-1001").Return(pr, nil)
	suite.prRepo.On("Merge", context.Background(), "pr-1001").Return(time.Now(), nil)

	res, err := suite.service.Merge(context.Background(), models.MergePullRequestReq{ID: "pr-1001"})

	suite.NotNil(res)
	suite.Nil(err)
	suite.Equal(models.StatusMerged, res.Status)
}

func (suite *PRServiceSuite) TestService_MergeAlreadyMerged() {
	pr := &models.PullRequest{
		ID:                "pr-1001",
		Name:              "Test PR",
		AuthorID:          "u1",
		Status:            models.StatusMerged,
		AssignedReviewers: []string{"u2"},
		MergedAt:          time.Now(),
	}
	suite.prRepo.On("GetByID", context.Background(), "pr-1001").Return(pr, nil)

	res, err := suite.service.Merge(context.Background(), models.MergePullRequestReq{ID: "pr-1001"})

	suite.NotNil(res)
	suite.Nil(err)
	suite.Equal(models.StatusMerged, res.Status)
}

// ====================================================================================================================
func (suite *PRServiceSuite) TestService_ReassignReviewerSuccess() {
	pr := &models.PullRequest{
		ID:                "pr-1001",
		AuthorID:          "u1",
		Status:            models.StatusOpen,
		AssignedReviewers: []string{"u2"},
	}
	suite.prRepo.On("GetByID", context.Background(), "pr-1001").Return(pr, nil)
	suite.userRepo.On("GetTeamIDByUserID", context.Background(), "u1").Return("team1", nil)
	suite.userRepo.On("CheckIfReviewer", context.Background(), "pr-1001", "u2").Return(true, nil)
	suite.userRepo.On("GetRandomActiveReviewer", context.Background(), "team1", "u1", []string{"u2"}).Return("u3", nil)
	suite.prRepo.On("ReassignReviewer", context.Background(), "pr-1001", "u2", "u3").Return(nil)

	updatedPR, newReviewer, err := suite.service.ReassignReviewer(context.Background(), "pr-1001", "u2")

	suite.NotNil(updatedPR)
	suite.Nil(err)
	suite.Equal("u3", newReviewer)
	suite.Equal([]string{"u3"}, updatedPR.AssignedReviewers)
}

func (suite *PRServiceSuite) TestService_ReassignReviewerNotAssigned() {
	pr := &models.PullRequest{
		ID:                "pr-1001",
		AuthorID:          "u1",
		Status:            models.StatusOpen,
		AssignedReviewers: []string{"u2"},
	}
	suite.prRepo.On("GetByID", context.Background(), "pr-1001").Return(pr, nil)

	suite.userRepo.On("GetTeamIDByUserID", context.Background(), "u1").Return("team1", nil)

	suite.userRepo.On("CheckIfReviewer", context.Background(), "pr-1001", "u3").Return(false, nil)

	updatedPR, newReviewer, err := suite.service.ReassignReviewer(context.Background(), "pr-1001", "u3")

	suite.Nil(updatedPR)
	suite.Equal("", newReviewer)
	suite.Equal(domainerrors.ErrNotAssigned, err)
}

func (suite *PRServiceSuite) TestService_ReassignReviewerPRMerged() {
	pr := &models.PullRequest{
		ID:     "pr-1001",
		Status: models.StatusMerged,
	}
	suite.prRepo.On("GetByID", context.Background(), "pr-1001").Return(pr, nil)

	updatedPR, newReviewer, err := suite.service.ReassignReviewer(context.Background(), "pr-1001", "u2")

	suite.Nil(updatedPR)
	suite.Equal("", newReviewer)
	suite.Equal(domainerrors.ErrPRMerged, err)
}
