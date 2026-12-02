package role

import (
	"net/http"

	dto "visitor-guard/internal/dto/role"
	"visitor-guard/internal/middleware"
	srv "visitor-guard/internal/services/role"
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
	result, err := c.service.FindAll(r.Context())
	if err != nil {
		return err
	}
	return response.JSON(w, http.StatusOK, result)
}

func (c *Controller) Options(w http.ResponseWriter, r *http.Request) error {
	result, err := c.service.Options(r.Context(), middleware.Actor(r))
	if err != nil {
		return err
	}
	return response.JSON(w, http.StatusOK, result)
}

func (c *Controller) Create(w http.ResponseWriter, r *http.Request) error {
	var req dto.SaveRequest
	if err := response.Decode(w, r, &req); err != nil {
		return err
	}
	id, err := c.service.Create(r.Context(), middleware.Actor(r), req)
	if err != nil {
		return err
	}
	return response.JSON(w, http.StatusCreated, map[string]int64{"id": id})
}

func (c *Controller) Update(w http.ResponseWriter, r *http.Request) error {
	id, err := request.ID(r)
	if err != nil {
		return err
	}
	var req dto.SaveRequest
	if err := response.Decode(w, r, &req); err != nil {
		return err
	}
	if err := c.service.Update(r.Context(), middleware.Actor(r), id, req); err != nil {
		return err
	}
	return response.NoContent(w)
}

func (c *Controller) Delete(w http.ResponseWriter, r *http.Request) error {
	id, err := request.ID(r)
	if err != nil {
		return err
	}
	if err := c.service.Delete(r.Context(), middleware.Actor(r), id); err != nil {
		return err
	}
	return response.NoContent(w)
}
