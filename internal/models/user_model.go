package models

type User struct {
	ID       string `json:"user_id"`
	Username string `json:"username"`
	TeamID   string `json:"-"`
	TeamName string `json:"-"`
	IsActive bool   `json:"is_active"`
}

type SetIsActiveReq struct {
	ID       string `json:"user_id" binding:"required"`
	IsActive bool   `json:"is_active"`
}

type UserRes struct {
	ID       string `json:"user_id"`
	Username string `json:"username"`
	TeamName string `json:"team_name"`
	IsActive bool   `json:"is_active"`
}
