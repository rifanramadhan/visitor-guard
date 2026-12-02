package role

type Role struct {
	ID          int64    `json:"id"`
	Name        string   `json:"name"`
	Description string   `json:"description"`
	UserCount   int      `json:"user_count"`
	Permissions []string `json:"permissions"`
}

type Option struct {
	ID   int64  `json:"id"`
	Name string `json:"name"`
}
