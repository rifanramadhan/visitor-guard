package middleware

import (
	"context"
	"net/http"

	user "visitor-guard/internal/models/user"
	authsrv "visitor-guard/internal/services/auth"
	"visitor-guard/internal/utils/request"
	"visitor-guard/internal/utils/response"
)

const CookieName = "vg_session"

type actorKey struct{}

type Auth struct {
	service authsrv.Service
}

func NewAuth(service authsrv.Service) Auth {
	return Auth{service}
}

func (a Auth) Require(permission string, next response.Handler) http.Handler {
	return a.RequireLogin(func(w http.ResponseWriter, r *http.Request) error {
		if !Actor(r).Can(permission) {
			return response.Forbidden("Anda tidak memiliki izin untuk tindakan ini.")
		}
		return next(w, r)
	})
}

func (a Auth) RequireLogin(next response.Handler) http.Handler {
	return response.Handler(func(w http.ResponseWriter, r *http.Request) error {
		cookie, err := r.Cookie(CookieName)
		if err != nil {
			return authsrv.ErrUnauthorized
		}
		u, err := a.service.Authenticate(r.Context(), cookie.Value)
		if err != nil {
			return err
		}
		return next(w, withActor(r, u))
	})
}

func Actor(r *http.Request) user.Actor {
	return r.Context().Value(actorKey{}).(user.Actor)
}

func withActor(r *http.Request, u user.User) *http.Request {
	actor := user.Actor{User: u, IP: request.ClientIP(r)}
	return r.WithContext(context.WithValue(r.Context(), actorKey{}, actor))
}
