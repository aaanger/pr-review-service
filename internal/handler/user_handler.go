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

type UserHandler struct {
	service service.IUserService
	log     *zap.Logger
}

func NewUserHandler(service service.IUserService, log *zap.Logger) *UserHandler {
	return &UserHandler{
		service: service,
		log:     log,
	}
}

func (h *UserHandler) SetIsActive(c *gin.Context) {
	log := h.log.With(
		zap.String("service", "users"),
		zap.String("method", "SetIsActive"))

	var req models.SetIsActiveReq

	err := c.ShouldBindJSON(&req)
	if err != nil {
		log.Error("invalid request body", zap.Error(err))
		apperrors.Response(c, http.StatusBadRequest, apperrors.INVALID_REQUEST_BODY, "invalid_request_body")
		return
	}

	user, err := h.service.SetIsActive(c.Request.Context(), &req)
	if errors.Is(err, domainerrors.ErrUserNotFound) {
		apperrors.Response(c, http.StatusNotFound, apperrors.NOT_FOUND, "resource not found")
		return
	}
	if err != nil {
		log.Error("failed to set user active", zap.Error(err))
		apperrors.Response(c, http.StatusInternalServerError, apperrors.INTERNAL_SERVER_ERROR, "internal_server_error")
		return
	}

	log.Info("user is_active set successfully", zap.Any("user", user))
	c.JSON(http.StatusOK, gin.H{
		"user": user,
	})
}

func (h *UserHandler) GetReviews(c *gin.Context) {
	log := h.log.With(
		zap.String("service", "users"),
		zap.String("method", "SetIsActive"))

	userID := c.Query("user_id")
	if userID == "" {
		apperrors.Response(c, http.StatusBadRequest, apperrors.INVALID_REQUEST_BODY, "invalid_request_body")
		return
	}

	reviews, err := h.service.GetReviews(c.Request.Context(), userID)
	if err != nil {
		log.Error("failed to get user reviews", zap.Error(err))
		apperrors.Response(c, http.StatusInternalServerError, apperrors.INTERNAL_SERVER_ERROR, "internal_server_error")
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"user_id":       userID,
		"pull_requests": reviews,
	})
}
