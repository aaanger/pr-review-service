package errors

import "errors"

var (
	ErrTeamExists   = errors.New("team_exists")
	ErrTeamNotFound = errors.New("team_not_found")
)
