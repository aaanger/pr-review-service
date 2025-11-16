package handler

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/aaanger/pr-review-service/internal/models"
	"github.com/aaanger/pr-review-service/internal/service/mocks"
	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/suite"
	"go.uber.org/zap"
)

type UserHandlerSuite struct {
	suite.Suite
	service *mocks.IUserService
	handler *UserHandler
	log     *zap.Logger
}

func (suite *UserHandlerSuite) SetupTest() {
	suite.service = mocks.NewIUserService(suite.T())
	suite.log, _ = zap.NewDevelopment()
	suite.handler = NewUserHandler(suite.service, suite.log)
}

func TestUserHandlerSuite(t *testing.T) {
	suite.Run(t, new(UserHandlerSuite))
}

// =====================================================================================================================

func (suite *UserHandlerSuite) TestHandler_GetReviewsSuccess() {
	userID := "u2"
	reviews := []models.PullRequestShort{
		{
			ID:       "pr-1001",
			Name:     "Add search",
			AuthorID: "u1",
			Status:   "OPEN",
		},
	}

	suite.service.On("GetReviews", context.Background(), userID).Return(reviews, nil).Once()

	router := gin.New()
	router.GET("/reviews", suite.handler.GetReviews)

	w := httptest.NewRecorder()
	r := httptest.NewRequest("GET", "/reviews?user_id="+userID, nil)
	router.ServeHTTP(w, r)

	var resp struct {
		UserID       string                    `json:"user_id"`
		PullRequests []models.PullRequestShort `json:"pull_requests"`
	}
	_ = json.Unmarshal(w.Body.Bytes(), &resp)

	suite.Equal(http.StatusOK, w.Code)
	suite.Equal(userID, resp.UserID)
	suite.Len(resp.PullRequests, 1)
	suite.Equal("pr-1001", resp.PullRequests[0].ID)
	suite.Equal("Add search", resp.PullRequests[0].Name)
	suite.Equal("u1", resp.PullRequests[0].AuthorID)
	suite.Equal("OPEN", resp.PullRequests[0].Status)
}

func (suite *UserHandlerSuite) TestHandler_GetReviewsMissingUserID() {
	router := gin.New()
	router.GET("/reviews", suite.handler.GetReviews)

	w := httptest.NewRecorder()
	r := httptest.NewRequest("GET", "/reviews", nil)
	router.ServeHTTP(w, r)

	var resp map[string]map[string]string
	_ = json.Unmarshal(w.Body.Bytes(), &resp)

	suite.Equal(http.StatusBadRequest, w.Code)
	suite.Equal("INVALID_REQUEST_BODY", resp["error"]["code"])
	suite.Equal("invalid_request_body", resp["error"]["message"])
}

func (suite *UserHandlerSuite) TestHandler_GetReviewsServiceError() {
	userID := "u2"

	suite.service.On("GetReviews", context.Background(), userID).Return(nil, errors.New("error")).Once()

	router := gin.New()
	router.GET("/reviews", suite.handler.GetReviews)

	w := httptest.NewRecorder()
	r := httptest.NewRequest("GET", "/reviews?user_id="+userID, nil)
	router.ServeHTTP(w, r)

	var resp map[string]map[string]string
	_ = json.Unmarshal(w.Body.Bytes(), &resp)

	suite.Equal(http.StatusInternalServerError, w.Code)
	suite.Equal("INTERNAL_SERVER_ERROR", resp["error"]["code"])
	suite.Equal("internal_server_error", resp["error"]["message"])
}
