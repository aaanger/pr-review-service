package handler

import (
	"bytes"
	"encoding/json"
	"errors"
	"github.com/stretchr/testify/mock"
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

type TeamHandlerSuite struct {
	suite.Suite
	service *mocks.ITeamService
	handler *TeamHandler
	logger  *zap.Logger
}

func (suite *TeamHandlerSuite) SetupTest() {
	suite.service = mocks.NewITeamService(suite.T())
	suite.logger, _ = zap.NewDevelopment()
	suite.handler = NewTeamHandler(suite.service, suite.logger)
}

func TestTeamHandlerSuite(t *testing.T) {
	suite.Run(t, new(TeamHandlerSuite))
}

// ====================================================================================================================
func (suite *TeamHandlerSuite) TestHandler_AddTeamSuccess() {
	req := &models.Team{Name: "team1"}
	res := &models.Team{Name: "team1"}

	suite.service.On("CreateTeam", mock.Anything, req).Return(res, nil).Once()

	requestBody, _ := json.Marshal(req)

	router := gin.New()
	router.POST("/add", suite.handler.AddTeam)

	w := httptest.NewRecorder()
	r := httptest.NewRequest("POST", "/add", bytes.NewBuffer(requestBody))
	router.ServeHTTP(w, r)

	suite.Equal(http.StatusCreated, w.Code)

	var response map[string]models.Team
	_ = json.Unmarshal(w.Body.Bytes(), &response)

	suite.Equal("team1", response["team"].Name)
}

// ====================================================================================================

func (suite *TeamHandlerSuite) TestHandler_AddTeamExists() {
	req := &models.Team{Name: "team1"}

	suite.service.On("CreateTeam", mock.Anything, req).Return(nil, domainerrors.ErrTeamExists).Once()

	requestBody, _ := json.Marshal(req)

	router := gin.New()
	router.POST("/add", suite.handler.AddTeam)

	w := httptest.NewRecorder()
	r := httptest.NewRequest("POST", "/add", bytes.NewBuffer(requestBody))
	router.ServeHTTP(w, r)

	suite.Equal(http.StatusBadRequest, w.Code)

	var resp map[string]map[string]string
	_ = json.Unmarshal(w.Body.Bytes(), &resp)

	suite.Equal("TEAM_EXISTS", resp["error"]["code"])
	suite.Equal("team_name already exists", resp["error"]["message"])
}

// ====================================================================================================

func (suite *TeamHandlerSuite) TestHandler_AddTeamInvalidJSON() {
	requestBody := []byte(`{""}`)

	router := gin.New()
	router.POST("/add", suite.handler.AddTeam)

	w := httptest.NewRecorder()
	r := httptest.NewRequest("POST", "/add", bytes.NewBuffer(requestBody))
	router.ServeHTTP(w, r)

	suite.Equal(http.StatusBadRequest, w.Code)

	var resp map[string]map[string]string
	_ = json.Unmarshal(w.Body.Bytes(), &resp)

	suite.Equal("INVALID_REQUEST_BODY", resp["error"]["code"])
	suite.Equal("invalid_request_body", resp["error"]["message"])
}

// ====================================================================================================

func (suite *TeamHandlerSuite) TestHandler_AddTeamServiceError() {
	req := &models.Team{Name: "team1"}

	suite.service.On("CreateTeam", mock.Anything, req).Return(nil, errors.New("error")).Once()

	requestBody, _ := json.Marshal(req)

	router := gin.New()
	router.POST("/add", suite.handler.AddTeam)

	w := httptest.NewRecorder()
	r := httptest.NewRequest("POST", "/add", bytes.NewBuffer(requestBody))
	router.ServeHTTP(w, r)

	suite.Equal(http.StatusInternalServerError, w.Code)

	var resp map[string]map[string]string
	_ = json.Unmarshal(w.Body.Bytes(), &resp)

	suite.Equal("INTERNAL_SERVER_ERROR", resp["error"]["code"])
	suite.Equal("internal_server_error", resp["error"]["message"])
}

// ====================================================================================================

func (suite *TeamHandlerSuite) TestHandler_GetTeamSuccess() {
	res := &models.Team{Name: "team1"}

	suite.service.On("GetTeam", mock.Anything, "team1").Return(res, nil).Once()

	router := gin.New()
	router.GET("/get", suite.handler.GetTeam)

	w := httptest.NewRecorder()
	r := httptest.NewRequest("GET", "/get?team_name=team1", nil)
	router.ServeHTTP(w, r)

	suite.Equal(http.StatusOK, w.Code)

	var teamRes models.Team
	_ = json.Unmarshal(w.Body.Bytes(), &teamRes)
	suite.Equal("team1", teamRes.Name)
}

// ====================================================================================================

func (suite *TeamHandlerSuite) TestHandler_GetTeamNotFound() {
	suite.service.On("GetTeam", mock.Anything, "team1").Return(nil, domainerrors.ErrTeamNotFound).Once()

	router := gin.New()
	router.GET("/get", suite.handler.GetTeam)

	w := httptest.NewRecorder()
	r := httptest.NewRequest("GET", "/get?team_name=team1", nil)
	router.ServeHTTP(w, r)

	suite.Equal(http.StatusNotFound, w.Code)

	var resp map[string]map[string]string
	_ = json.Unmarshal(w.Body.Bytes(), &resp)

	suite.Equal("NOT_FOUND", resp["error"]["code"])
	suite.Equal("resource not found", resp["error"]["message"])
}

// ====================================================================================================

func (suite *TeamHandlerSuite) TestHandler_GetTeamServiceError() {
	suite.service.On("GetTeam", mock.Anything, "team1").Return(nil, errors.New("error")).Once()

	router := gin.New()
	router.GET("/get", suite.handler.GetTeam)

	w := httptest.NewRecorder()
	r := httptest.NewRequest("GET", "/get?team_name=team1", nil)
	router.ServeHTTP(w, r)

	suite.Equal(http.StatusInternalServerError, w.Code)

	var resp map[string]map[string]string
	_ = json.Unmarshal(w.Body.Bytes(), &resp)

	suite.Equal("INTERNAL_SERVER_ERROR", resp["error"]["code"])
	suite.Equal("internal_server_error", resp["error"]["message"])
}
