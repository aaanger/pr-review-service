package models

import (
	"time"
)

const (
	StatusOpen   = "OPEN"
	StatusMerged = "MERGED"
)

type PullRequest struct {
	ID                string    `json:"pull_request_id" binding:"required"`
	Name              string    `json:"pull_request_name" binding:"required"`
	AuthorID          string    `json:"author_id" binding:"required"`
	Status            string    `json:"status"`
	AssignedReviewers []string  `json:"assigned_reviewers"`
	NeedMoreReviewers bool      `json:"-"`
	MergedAt          time.Time `json:"-"`
}

type PullRequestShort struct {
	ID       string `json:"pull_request_id" binding:"required"`
	Name     string `json:"pull_request_name" binding:"required"`
	AuthorID string `json:"author_id" binding:"required"`
	Status   string `json:"status"`
}

type CreatePullRequest struct {
	ID       string `json:"pull_request_id" binding:"required"`
	Name     string `json:"pull_request_name" binding:"required"`
	AuthorID string `json:"author_id" binding:"required"`
}

type MergePullRequestReq struct {
	ID string `json:"pull_request_id" binding:"required"`
}

type MergePullRequestRes struct {
	ID                string    `json:"pull_request_id" binding:"required"`
	Name              string    `json:"pull_request_name" binding:"required"`
	AuthorID          string    `json:"author_id" binding:"required"`
	Status            string    `json:"status"`
	AssignedReviewers []string  `json:"assigned_reviewers"`
	MergedAt          time.Time `json:"merged_at"`
}

type ReassignReq struct {
	PullRequestID string `json:"pull_request_id"`
	OldReviewerID string `json:"old_reviewer_id"`
}
