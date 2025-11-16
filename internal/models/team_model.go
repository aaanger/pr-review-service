package models

type Team struct {
	ID      int    `json:"-"`
	Name    string `json:"team_name"`
	Members []TeamMember
}

type TeamMember struct {
	ID       string `json:"user_id"`
	Username string `json:"username"`
	IsActive bool   `json:"is_active"`
}
