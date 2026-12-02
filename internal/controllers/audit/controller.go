package audit

import (
	"net/http"

	dto "visitor-guard/internal/dto/audit"
	srv "visitor-guard/internal/services/audit"
	"visitor-guard/internal/utils/request"
	"visitor-guard/internal/utils/response"
)

type Controller struct {
	service srv.Service
}

func NewController(service srv.Service) *Controller {
	return &Controller{service}
}

func (c *Controller) FindAll(w http.ResponseWriter, r *http.Request) error {
	query := r.URL.Query()
	result, err := c.service.FindAll(r.Context(), dto.FilterRequest{
		Page: request.QueryPage(r), Action: query.Get("action"), Entity: query.Get("entity"),
	})
	if err != nil {
		return err
	}
	return response.JSON(w, http.StatusOK, result)
}
