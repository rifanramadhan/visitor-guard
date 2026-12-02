package request

import (
	"net"
	"net/http"
	"strconv"

	"visitor-guard/internal/utils/response"
)

const (
	defaultLimit = 10
	maxLimit     = 100
	maxPage      = 1_000_000
)

type Page struct {
	Page  int `json:"page"`
	Limit int `json:"limit"`
}

func (p Page) Bounds() (limit, offset int) {
	limit = p.Limit
	if limit < 1 {
		limit = defaultLimit
	}
	limit = min(limit, maxLimit)
	return limit, (min(max(p.Page, 1), maxPage) - 1) * limit
}

func ID(r *http.Request) (int64, error) {
	id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil {
		return 0, response.NotFound("Data tidak ditemukan.")
	}
	return id, nil
}

func QueryPage(r *http.Request) Page {
	page, _ := strconv.Atoi(r.URL.Query().Get("page"))
	limit, _ := strconv.Atoi(r.URL.Query().Get("limit"))
	return Page{page, limit}
}

func ClientIP(r *http.Request) string {
	host, _, err := net.SplitHostPort(r.RemoteAddr)
	if err != nil {
		return r.RemoteAddr
	}
	return host
}
