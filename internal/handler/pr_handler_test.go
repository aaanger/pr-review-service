package handler

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"

	domainerrors "github.com/aaanger/pr-review-service/internal/errors"
	"github.com/aaanger/pr-review-service/internal/models"
	"github.com/aaanger/pr-review-service/internal/service/mocks"
	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/suite"
	"go.uber.org/zap"
)

type PRHandlerSuite struct {
	suite.Suite
	service *mocks.IPRService
	handler *PRHandler
	logger  *zap.Logger
}

func (suite *PRHandlerSuite) SetupTest() {
	suite.service = mocks.NewIPRService(suite.T())
	suite.logger, _ = zap.NewDevelopment()
	suite.handler = NewPRHandler(suite.service, suite.logger)
}

func TestPRHandlerSuite(t *testing.T) {
	suite.Run(t, new(PRHandlerSuite))
}

// ====================================================================================================================
func (suite *PRHandlerSuite) TestHandler_CreatePRSuccess() {
	req := &models.CreatePullRequest{
		ID:       "pr-1001",
		Name:     "PR Test",
		AuthorID: "u1",
	}

	pr := &models.PullRequest{
		ID:       "pr-1001",
		Name:     "PR Test",
		AuthorID: "u1",
	}

	suite.service.On("Create", context.Background(), req).Return(pr, nil).Once()

	requestBody, _ := json.Marshal(req)

	router := gin.New()
	router.POST("/create", suite.handler.Create)
	w := httptest.NewRecorder()
	r := httptest.NewRequest("POST", "/create", bytes.NewBuffer(requestBody))
	router.ServeHTTP(w, r)

	var response struct {
		PR models.PullRequest `json:"pr"`
	}
	err := json.Unmarshal(w.Body.Bytes(), &response)
	suite.NoError(err)

	suite.Equal(http.StatusCreated, w.Code)
	suite.Equal("pr-1001", response.PR.ID)
	suite.Equal("PR Test", response.PR.Name)
}

func (suite *PRHandlerSuite) TestHandler_CreatePRAuthorNotFound() {
	req := &models.CreatePullRequest{ID: "pr-1001", Name: "PR Test", AuthorID: "u1"}
	suite.service.On("Create", context.Background(), req).Return(nil, domainerrors.ErrAuthorNotFound).Once()

	requestBody, _ := json.Marshal(req)

	router := gin.New()
	router.POST("/create", suite.handler.Create)
	w := httptest.NewRecorder()
	r := httptest.NewRequest("POST", "/create", bytes.NewBuffer(requestBody))
	router.ServeHTTP(w, r)

	suite.Equal(http.StatusNotFound, w.Code)
}

// ====================================================================================================================
func (suite *PRHandlerSuite) TestHandler_MergePRSuccess() {
	req := models.MergePullRequestReq{ID: "pr-1001"}
	res := &models.MergePullRequestRes{ID: "pr-1001", Status: models.StatusMerged}

	suite.service.On("Merge", context.Background(), req).Return(res, nil).Once()

	requestBody, _ := json.Marshal(req)

	router := gin.New()
	router.POST("/merge", suite.handler.Merge)
	w := httptest.NewRecorder()
	r := httptest.NewRequest("POST", "/merge", bytes.NewBuffer(requestBody))
	router.ServeHTTP(w, r)

	var response struct {
		PR models.MergePullRequestRes `json:"pr"`
	}
	err := json.Unmarshal(w.Body.Bytes(), &response)
	suite.NoError(err)

	suite.Equal(http.StatusOK, w.Code)
	suite.Equal("pr-1001", response.PR.ID)
}

func (suite *PRHandlerSuite) TestHandler_MergePRNotFound() {
	req := models.MergePullRequestReq{ID: "pr-1001"}
	suite.service.On("Merge", context.Background(), req).Return(nil, domainerrors.ErrPRNotFound).Once()

	requestBody, _ := json.Marshal(req)

	router := gin.New()
	router.POST("/merge", suite.handler.Merge)
	w := httptest.NewRecorder()
	r := httptest.NewRequest("POST", "/merge", bytes.NewBuffer(requestBody))
	router.ServeHTTP(w, r)

	suite.Equal(http.StatusNotFound, w.Code)
}

// ====================================================================================================================
func (suite *PRHandlerSuite) TestHandler_ReassignPRSuccess() {
	req := &models.ReassignReq{PullRequestID: "pr-1001", OldReviewerID: "u2"}
	pr := &models.PullRequest{ID: "pr-1001", AuthorID: "u1", AssignedReviewers: []string{"u3"}}

	suite.service.On("ReassignReviewer", context.Background(), "pr-1001", "u2").Return(pr, "u3", nil).Once()

	requestBody, _ := json.Marshal(req)

	router := gin.New()
	router.POST("/reassign", suite.handler.Reassign)
	w := httptest.NewRecorder()
	r := httptest.NewRequest("POST", "/reassign", bytes.NewBuffer(requestBody))
	router.ServeHTTP(w, r)

	var response struct {
		PR         models.PullRequest `json:"pr"`
		ReplacedBy string             `json:"replaced_by"`
	}
	err := json.Unmarshal(w.Body.Bytes(), &response)
	suite.NoError(err)

	suite.Equal(http.StatusOK, w.Code)
	suite.Equal("pr-1001", response.PR.ID)
	suite.Equal("u3", response.ReplacedBy)
}

func (suite *PRHandlerSuite) TestHandler_ReassignPRNotAssigned() {
	req := &models.ReassignReq{PullRequestID: "pr-1001", OldReviewerID: "u2"}
	suite.service.On("ReassignReviewer", context.Background(), "pr-1001", "u2").Return(nil, "", domainerrors.ErrNotAssigned).Once()

	requestBody, _ := json.Marshal(req)

	router := gin.New()
	router.POST("/reassign", suite.handler.Reassign)
	w := httptest.NewRecorder()
	r := httptest.NewRequest("POST", "/reassign", bytes.NewBuffer(requestBody))
	router.ServeHTTP(w, r)

	suite.Equal(http.StatusConflict, w.Code)
}

func (suite *PRHandlerSuite) TestHandler_ReassignPRNoCandidate() {
	req := &models.ReassignReq{PullRequestID: "pr-1001", OldReviewerID: "u2"}
	suite.service.On("ReassignReviewer", context.Background(), "pr-1001", "u2").Return(nil, "", domainerrors.ErrNoCandidate).Once()

	requestBody, _ := json.Marshal(req)

	router := gin.New()
	router.POST("/reassign", suite.handler.Reassign)
	w := httptest.NewRecorder()
	r := httptest.NewRequest("POST", "/reassign", bytes.NewBuffer(requestBody))
	router.ServeHTTP(w, r)

	suite.Equal(http.StatusConflict, w.Code)
}

func (suite *PRHandlerSuite) TestHandler_ReassignPRMerged() {
	req := &models.ReassignReq{PullRequestID: "pr-1001", OldReviewerID: "u2"}
	suite.service.On("ReassignReviewer", context.Background(), "pr-1001", "u2").Return(nil, "", domainerrors.ErrPRMerged).Once()

	requestBody, _ := json.Marshal(req)

	router := gin.New()
	router.POST("/reassign", suite.handler.Reassign)
	w := httptest.NewRecorder()
	r := httptest.NewRequest("POST", "/reassign", bytes.NewBuffer(requestBody))
	router.ServeHTTP(w, r)

	suite.Equal(http.StatusConflict, w.Code)
}

func (suite *PRHandlerSuite) TestHandler_ReassignPRNotFound() {
	req := &models.ReassignReq{PullRequestID: "pr-1001", OldReviewerID: "u2"}
	suite.service.On("ReassignReviewer", context.Background(), "pr-1001", "u2").Return(nil, "", domainerrors.ErrPRNotFound).Once()

	requestBody, _ := json.Marshal(req)

	router := gin.New()
	router.POST("/reassign", suite.handler.Reassign)
	w := httptest.NewRecorder()
	r := httptest.NewRequest("POST", "/reassign", bytes.NewBuffer(requestBody))
	router.ServeHTTP(w, r)

	suite.Equal(http.StatusNotFound, w.Code)
}

// ====================================================================================================================
func (suite *PRHandlerSuite) TestHandler_CreatePRServiceError() {
	req := &models.CreatePullRequest{
		ID:       "pr-1001",
		Name:     "PR Test",
		AuthorID: "u1",
	}
	suite.service.On("Create", context.Background(), req).Return(nil, errors.New("error")).Once()

	requestBody, _ := json.Marshal(req)

	router := gin.New()
	router.POST("/create", suite.handler.Create)
	w := httptest.NewRecorder()
	r := httptest.NewRequest("POST", "/create", bytes.NewBuffer(requestBody))
	router.ServeHTTP(w, r)

	suite.Equal(http.StatusInternalServerError, w.Code)
}
