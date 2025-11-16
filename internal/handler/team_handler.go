package handler

import (
	"errors"
	domainerrors "github.com/aaanger/pr-review-service/internal/errors"
	"github.com/aaanger/pr-review-service/internal/models"
	"github.com/aaanger/pr-review-service/internal/service"
	apperrors "github.com/aaanger/pr-review-service/pkg/errors"
	"github.com/gin-gonic/gin"
	"go.uber.org/zap"
	"net/http"
)

type TeamHandler struct {
	service service.ITeamService
	log     *zap.Logger
}

func NewTeamHandler(service service.ITeamService, log *zap.Logger) *TeamHandler {
	return &TeamHandler{
		service: service,
		log:     log,
	}
}

func (h *TeamHandler) AddTeam(c *gin.Context) {
	log := h.log.With(
		zap.String("service", "teams"),
		zap.String("method", "AddTeam"))

	var req models.Team

	err := c.ShouldBindJSON(&req)
	if err != nil {
		log.Error("invalid request body", zap.Error(err))
		apperrors.Response(c, http.StatusBadRequest, apperrors.INVALID_REQUEST_BODY, "invalid_request_body")
		return
	}

	team, err := h.service.CreateTeam(c.Request.Context(), &req)
	if errors.Is(err, domainerrors.ErrTeamExists) {
		apperrors.Response(c, http.StatusBadRequest, apperrors.TEAM_EXISTS, "team_name already exists")
		return
	}
	if err != nil {
		log.Error("failed to add team", zap.Error(err))
		apperrors.Response(c, http.StatusInternalServerError, apperrors.INTERNAL_SERVER_ERROR, "internal_server_error")
		return
	}

	log.Info("Team added", zap.Any("team", team))
	c.JSON(http.StatusCreated, gin.H{
		"team": team,
	})
}

func (h *TeamHandler) GetTeam(c *gin.Context) {
	log := h.log.With(
		zap.String("service", "teams"),
		zap.String("method", "GetTeam"))

	name := c.Query("team_name")

	team, err := h.service.GetTeam(c.Request.Context(), name)
	if errors.Is(err, domainerrors.ErrTeamNotFound) {
		apperrors.Response(c, http.StatusNotFound, apperrors.NOT_FOUND, "resource not found")
		return
	}
	if err != nil {
		log.Error("failed to get team", zap.Error(err))
		apperrors.Response(c, http.StatusInternalServerError, apperrors.INTERNAL_SERVER_ERROR, "internal_server_error")
		return
	}

	c.JSON(http.StatusOK, team)
}
