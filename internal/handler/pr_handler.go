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

type PRHandler struct {
	service service.IPRService
	log     *zap.Logger
}

func NewPRHandler(service service.IPRService, log *zap.Logger) *PRHandler {
	return &PRHandler{
		service: service,
		log:     log,
	}
}

func (h *PRHandler) Create(c *gin.Context) {
	log := h.log.With(
		zap.String("service", "pull_requests"),
		zap.String("method", "Create"))

	var req models.CreatePullRequest

	err := c.ShouldBindJSON(&req)
	if err != nil {
		log.Error("invalid request body", zap.Error(err))
		apperrors.Response(c, http.StatusBadRequest, apperrors.INVALID_REQUEST_BODY, "invalid_request_body")
		return
	}

	pr, err := h.service.Create(c.Request.Context(), &req)
	if errors.Is(err, domainerrors.ErrAuthorNotFound) {
		apperrors.Response(c, http.StatusNotFound, apperrors.NOT_FOUND, "resource not found")
		return
	}
	if errors.Is(err, domainerrors.ErrPRExists) {
		apperrors.Response(c, http.StatusConflict, apperrors.PR_EXISTS, "PR is already exists")
		return
	}
	if err != nil {
		log.Error("failed to create pull request", zap.Error(err))
		apperrors.Response(c, http.StatusInternalServerError, apperrors.INTERNAL_SERVER_ERROR, "internal_server_error")
		return
	}

	log.Info("Pull request created", zap.Any("pr", pr))
	c.JSON(http.StatusCreated, gin.H{
		"pr": pr,
	})
}

func (h *PRHandler) Merge(c *gin.Context) {
	log := h.log.With(
		zap.String("service", "pull_requests"),
		zap.String("method", "Merge"))

	var req models.MergePullRequestReq

	err := c.ShouldBindJSON(&req)
	if err != nil {
		log.Error("invalid request body", zap.Error(err))
		apperrors.Response(c, http.StatusBadRequest, apperrors.INVALID_REQUEST_BODY, "invalid_request_body")
		return
	}

	pr, err := h.service.Merge(c.Request.Context(), req)
	if errors.Is(err, domainerrors.ErrPRNotFound) {
		apperrors.Response(c, http.StatusNotFound, apperrors.NOT_FOUND, "resource not found")
		return
	}
	if err != nil {
		log.Error("failed to merge pull request", zap.Error(err))
		apperrors.Response(c, http.StatusInternalServerError, apperrors.INTERNAL_SERVER_ERROR, "internal_server_error")
		return
	}

	log.Info("Pull request merged", zap.Any("pr", pr))
	c.JSON(http.StatusOK, gin.H{
		"pr": pr,
	})
}

func (h *PRHandler) Reassign(c *gin.Context) {
	log := h.log.With(
		zap.String("service", "pull_requests"),
		zap.String("method", "Reassign"))

	var req models.ReassignReq

	err := c.ShouldBindJSON(&req)
	if err != nil {
		log.Error("invalid request body", zap.Error(err))
		apperrors.Response(c, http.StatusBadRequest, apperrors.INVALID_REQUEST_BODY, "invalid_request_body")
		return
	}

	pr, newReviewerID, err := h.service.ReassignReviewer(c.Request.Context(), req.PullRequestID, req.OldReviewerID)
	if errors.Is(err, domainerrors.ErrPRNotFound) {
		apperrors.Response(c, http.StatusNotFound, apperrors.NOT_FOUND, "resource not found")
		return
	}
	if errors.Is(err, domainerrors.ErrPRMerged) {
		apperrors.Response(c, http.StatusConflict, apperrors.PR_MERGED, "cannot reassign on merged PR")
		return
	}
	if errors.Is(err, domainerrors.ErrNotAssigned) {
		apperrors.Response(c, http.StatusConflict, apperrors.NOT_ASSIGNED, "reviewer is not assigned to this PR")
		return
	}
	if errors.Is(err, domainerrors.ErrNoCandidate) {
		apperrors.Response(c, http.StatusConflict, apperrors.NO_CANDIDATE, "no active replacement candidate in team")
		return
	}
	if err != nil {
		log.Error("failed to merge pull request", zap.Error(err))
		apperrors.Response(c, http.StatusInternalServerError, apperrors.INTERNAL_SERVER_ERROR, "internal_server_error")
		return
	}

	log.Info("Reviewer reassigned", zap.Any("pr", pr), zap.String("replaced_by", newReviewerID))
	c.JSON(http.StatusOK, gin.H{
		"pr":          pr,
		"replaced_by": newReviewerID,
	})
}
