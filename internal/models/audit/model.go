package audit

type Entry struct {
	ActorID  *int64
	Action   string
	Entity   string
	EntityID *int64
	IP       string
}

type Log struct {
	ID        int64  `json:"id"`
	Actor     string `json:"actor"`
	Action    string `json:"action"`
	Entity    string `json:"entity"`
	EntityID  *int64 `json:"entity_id"`
	IP        string `json:"ip"`
	CreatedAt string `json:"created_at"`
}
