package service

import (
	"context"
	"errors"
	domainerrors "github.com/aaanger/pr-review-service/internal/errors"
	"github.com/aaanger/pr-review-service/internal/models"
	"github.com/aaanger/pr-review-service/internal/repository"
)

//go:generate mockery --name=IPRService

type IPRService interface {
	Create(ctx context.Context, req *models.CreatePullRequest) (*models.PullRequest, error)
	Merge(ctx context.Context, req models.MergePullRequestReq) (*models.MergePullRequestRes, error)
	ReassignReviewer(ctx context.Context, prID, oldReviewerID string) (*models.PullRequest, string, error)
}

type PRService struct {
	prRepo   repository.IPRRepository
	userRepo repository.IUserRepository
}

func NewPRService(prRepo repository.IPRRepository, userRepo repository.IUserRepository) *PRService {
	return &PRService{
		prRepo:   prRepo,
		userRepo: userRepo,
	}
}

func (s *PRService) Create(ctx context.Context, req *models.CreatePullRequest) (*models.PullRequest, error) {
	exists, err := s.prRepo.CheckIfPRExists(ctx, req.ID)
	if err != nil {
		return nil, err
	}
	if exists {
		return nil, domainerrors.ErrPRExists
	}

	teamID, err := s.userRepo.GetTeamIDByUserID(ctx, req.AuthorID)
	if errors.Is(err, domainerrors.ErrUserNotFound) {
		return nil, domainerrors.ErrAuthorNotFound
	}
	if err != nil {
		return nil, err
	}

	teamMembers, err := s.userRepo.GetRandomActiveTeamMembers(ctx, teamID, req.AuthorID, 2)
	if err != nil {
		return nil, err
	}

	pr := &models.PullRequest{
		ID:                req.ID,
		Name:              req.Name,
		AuthorID:          req.AuthorID,
		Status:            models.StatusOpen,
		AssignedReviewers: teamMembers,
	}

	if len(teamMembers) < 2 {
		pr.NeedMoreReviewers = true
	}

	err = s.prRepo.Create(ctx, pr)
	if err != nil {
		return nil, err
	}
	return pr, nil
}

func (s *PRService) Merge(ctx context.Context, req models.MergePullRequestReq) (*models.MergePullRequestRes, error) {
	pr, err := s.prRepo.GetByID(ctx, req.ID)
	if err != nil {
		return nil, err
	}

	if pr.Status == models.StatusMerged {
		return &models.MergePullRequestRes{
			ID:                pr.ID,
			Name:              pr.Name,
			AuthorID:          pr.AuthorID,
			Status:            pr.Status,
			AssignedReviewers: pr.AssignedReviewers,
			MergedAt:          pr.MergedAt,
		}, nil
	}

	mergedAt, err := s.prRepo.Merge(ctx, req.ID)
	if err != nil {
		return nil, err
	}

	return &models.MergePullRequestRes{
		ID:                pr.ID,
		Name:              pr.Name,
		AuthorID:          pr.AuthorID,
		Status:            models.StatusMerged,
		AssignedReviewers: pr.AssignedReviewers,
		MergedAt:          mergedAt,
	}, nil
}

func (s *PRService) ReassignReviewer(ctx context.Context, prID, oldReviewerID string) (*models.PullRequest, string, error) {
	pr, err := s.prRepo.GetByID(ctx, prID)
	if err != nil {
		return nil, "", err
	}

	if pr.Status == models.StatusMerged {
		return nil, "", domainerrors.ErrPRMerged
	}

	teamID, err := s.userRepo.GetTeamIDByUserID(ctx, pr.AuthorID)
	if errors.Is(err, domainerrors.ErrUserNotFound) {
		return nil, "", domainerrors.ErrAuthorNotFound
	}
	if err != nil {
		return nil, "", err
	}

	isAssigned, err := s.userRepo.CheckIfReviewer(ctx, pr.ID, oldReviewerID)
	if err != nil {
		return nil, "", err
	}
	if !isAssigned {
		return nil, "", domainerrors.ErrNotAssigned
	}

	newReviewerID, err := s.userRepo.GetRandomActiveReviewer(ctx, teamID, pr.AuthorID, pr.AssignedReviewers)
	if errors.Is(err, domainerrors.ErrNoCandidate) {
		return nil, "", domainerrors.ErrNoCandidate
	}
	if err != nil {
		return nil, "", err
	}

	err = s.prRepo.ReassignReviewer(ctx, prID, oldReviewerID, newReviewerID)
	if err != nil {
		return nil, "", err
	}

	for i, reviewer := range pr.AssignedReviewers {
		if reviewer == oldReviewerID {
			pr.AssignedReviewers[i] = newReviewerID
			break
		}
	}

	return pr, newReviewerID, nil
}
