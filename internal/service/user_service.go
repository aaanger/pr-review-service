package service

import (
	"context"
	"github.com/aaanger/pr-review-service/internal/models"
	"github.com/aaanger/pr-review-service/internal/repository"
)

//go:generate mockery --name=IUserService

type IUserService interface {
	SetIsActive(ctx context.Context, req *models.SetIsActiveReq) (*models.UserRes, error)
	GetReviews(ctx context.Context, userID string) ([]models.PullRequestShort, error)
}

type UserService struct {
	repo repository.IUserRepository
}

func NewUserService(repo repository.IUserRepository) *UserService {
	return &UserService{
		repo: repo,
	}
}

func (s *UserService) SetIsActive(ctx context.Context, req *models.SetIsActiveReq) (*models.UserRes, error) {
	return s.repo.SetIsActive(ctx, req)
}

func (s *UserService) GetReviews(ctx context.Context, userID string) ([]models.PullRequestShort, error) {
	return s.repo.GetReviews(ctx, userID)
}
