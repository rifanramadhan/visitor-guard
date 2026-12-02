package auth

import (
	"net/http"

	dto "visitor-guard/internal/dto/auth"
	"visitor-guard/internal/middleware"
	srv "visitor-guard/internal/services/auth"
	"visitor-guard/internal/utils/request"
	"visitor-guard/internal/utils/response"
)

type Controller struct {
	service srv.Service
	secure  bool
}

func NewController(service srv.Service, secure bool) *Controller {
	return &Controller{service, secure}
}

func (c *Controller) Login(w http.ResponseWriter, r *http.Request) error {
	var req dto.LoginRequest
	if err := response.Decode(w, r, &req); err != nil {
		return err
	}
	user, token, err := c.service.Login(r.Context(), req, request.ClientIP(r))
	if err != nil {
		return err
	}
	c.setCookie(w, token, 0)
	return response.JSON(w, http.StatusOK, user)
}

func (c *Controller) Logout(w http.ResponseWriter, r *http.Request) error {
	cookie, err := r.Cookie(middleware.CookieName)
	if err != nil {
		return srv.ErrUnauthorized
	}
	if err := c.service.Logout(r.Context(), middleware.Actor(r), cookie.Value); err != nil {
		return err
	}
	c.setCookie(w, "", -1)
	return response.NoContent(w)
}

func (c *Controller) Me(w http.ResponseWriter, r *http.Request) error {
	return response.JSON(w, http.StatusOK, middleware.Actor(r).User)
}

func (c *Controller) setCookie(w http.ResponseWriter, value string, maxAge int) {
	http.SetCookie(w, &http.Cookie{
		Name: middleware.CookieName, Value: value, Path: "/", MaxAge: maxAge,
		HttpOnly: true, Secure: c.secure, SameSite: http.SameSiteStrictMode,
	})
}
