package audit

import "visitor-guard/internal/utils/request"

type FilterRequest struct {
	request.Page
	Action string
	Entity string
}
