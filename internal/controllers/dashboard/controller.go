package dashboard

import (
	"net/http"

	srv "visitor-guard/internal/services/dashboard"
	"visitor-guard/internal/utils/response"
)

type Controller struct {
	service srv.Service
}

func NewController(service srv.Service) *Controller {
	return &Controller{service}
}

func (c *Controller) Find(w http.ResponseWriter, r *http.Request) error {
	result, err := c.service.Find(r.Context(), r.URL.Query().Get("period"))
	if err != nil {
		return err
	}
	return response.JSON(w, http.StatusOK, result)
}
