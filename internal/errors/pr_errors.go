package errors

import "errors"

var (
	ErrAuthorNotFound = errors.New("author_not_found")
	ErrPRExists       = errors.New("pr_exists")
	ErrPRNotFound     = errors.New("pr_not_found")
	ErrPRMerged       = errors.New("pr_merged")
	ErrNoCandidate    = errors.New("no_candidate")
	ErrNotAssigned    = errors.New("reviewer_not_assigned")
)
