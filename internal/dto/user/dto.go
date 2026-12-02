package user

import "visitor-guard/internal/utils/request"

type SaveRequest struct {
	Username string `json:"username"`
	Email    string `json:"email"`
	Name     string `json:"name"`
	Password string `json:"password"`
	RoleID   int64  `json:"role_id"`
	Active   bool   `json:"active"`
}

type FilterRequest struct {
	request.Page
	Query string
}
