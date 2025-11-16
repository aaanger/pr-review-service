package service

import (
	"context"
	domainerrors "github.com/aaanger/pr-review-service/internal/errors"
	"github.com/aaanger/pr-review-service/internal/models"
	"github.com/aaanger/pr-review-service/internal/repository"
)

//go:generate mockery --name=ITeamService

type ITeamService interface {
	CreateTeam(ctx context.Context, team *models.Team) (*models.Team, error)
	GetTeam(ctx context.Context, name string) (*models.Team, error)
}

type TeamService struct {
	repo repository.ITeamRepository
}

func NewTeamService(repository repository.ITeamRepository) *TeamService {
	return &TeamService{
		repo: repository,
	}
}

func (s *TeamService) CreateTeam(ctx context.Context, team *models.Team) (*models.Team, error) {
	exists, err := s.repo.CheckIfExists(ctx, team.Name)
	if err != nil {
		return nil, err
	}
	if exists {
		return nil, domainerrors.ErrTeamExists
	}

	return s.repo.CreateTeam(ctx, team)
}

func (s *TeamService) GetTeam(ctx context.Context, name string) (*models.Team, error) {
	return s.repo.GetTeam(ctx, name)
}
