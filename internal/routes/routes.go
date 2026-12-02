package routes

import (
	"context"
	"database/sql"
	"io/fs"
	"net/http"
	"time"

	"visitor-guard/config"
	auditctl "visitor-guard/internal/controllers/audit"
	authctl "visitor-guard/internal/controllers/auth"
	dashboardctl "visitor-guard/internal/controllers/dashboard"
	rolectl "visitor-guard/internal/controllers/role"
	userctl "visitor-guard/internal/controllers/user"
	visitctl "visitor-guard/internal/controllers/visit"
	userdto "visitor-guard/internal/dto/user"
	"visitor-guard/internal/enums"
	"visitor-guard/internal/middleware"
	auditrepo "visitor-guard/internal/repositories/audit"
	authrepo "visitor-guard/internal/repositories/auth"
	dashboardrepo "visitor-guard/internal/repositories/dashboard"
	rolerepo "visitor-guard/internal/repositories/role"
	userrepo "visitor-guard/internal/repositories/user"
	visitrepo "visitor-guard/internal/repositories/visit"
	auditsrv "visitor-guard/internal/services/audit"
	authsrv "visitor-guard/internal/services/auth"
	dashboardsrv "visitor-guard/internal/services/dashboard"
	rolesrv "visitor-guard/internal/services/role"
	usersrv "visitor-guard/internal/services/user"
	visitsrv "visitor-guard/internal/services/visit"
	"visitor-guard/internal/utils/response"
	"visitor-guard/internal/utils/spa"
)

type App struct {
	Users   usersrv.Service
	Visits  visitsrv.Service
	Handler http.Handler
}

func New(conn *sql.DB, cfg config.Config, dist fs.FS, now func() time.Time) (*App, error) {
	auditRepo := auditrepo.NewRepository(conn)
	roleRepo := rolerepo.NewRepository(conn)
	authService, err := authsrv.NewService(authrepo.NewRepository(conn), roleRepo, auditRepo, now)
	if err != nil {
		return nil, err
	}
	roleService := rolesrv.NewService(roleRepo)
	app := &App{
		Users:  usersrv.NewService(userrepo.NewRepository(conn), roleService),
		Visits: visitsrv.NewService(visitrepo.NewRepository(conn), auditRepo, cfg.PhotoDir()),
	}

	mux := http.NewServeMux()
	guard := middleware.NewAuth(authService)
	setupAuth(mux, guard, authctl.NewController(authService, !cfg.Dev))
	setupVisits(mux, guard, visitctl.NewController(app.Visits))
	setupUsers(mux, guard, userctl.NewController(app.Users))
	setupRoles(mux, guard, rolectl.NewController(roleService))

	dashboard := dashboardctl.NewController(dashboardsrv.NewService(dashboardrepo.NewRepository(conn)))
	mux.Handle("GET /api/dashboard", guard.Require(enums.DashboardView, dashboard.Find))
	audit := auditctl.NewController(auditsrv.NewService(auditRepo))
	mux.Handle("GET /api/audit", guard.Require(enums.AuditView, audit.FindAll))

	mux.Handle("/api/", response.Handler(func(http.ResponseWriter, *http.Request) error {
		return response.NotFound("Alamat tidak ditemukan.")
	}))
	mux.Handle("/", spa.Handler(dist))
	app.Handler = middleware.Secure(mux)
	return app, nil
}

func (a *App) EnsureAdmin(ctx context.Context, req userdto.SaveRequest) error {
	req.RoleID, req.Active = enums.SuperAdminRoleID, true
	return a.Users.EnsureAdmin(ctx, req)
}

func setupAuth(mux *http.ServeMux, guard middleware.Auth, c *authctl.Controller) {
	mux.Handle("POST /api/login", response.Handler(c.Login))
	mux.Handle("POST /api/logout", guard.RequireLogin(c.Logout))
	mux.Handle("GET /api/me", guard.RequireLogin(c.Me))
}

func setupVisits(mux *http.ServeMux, guard middleware.Auth, c *visitctl.Controller) {
	mux.Handle("POST /api/visits/search", guard.Require(enums.VisitorView, c.Search))
	mux.Handle("POST /api/visits/export", guard.Require(enums.VisitorExport, c.Export))
	mux.Handle("POST /api/visits", guard.Require(enums.ScanCreate, c.CheckIn))
	mux.Handle("GET /api/visits/{id}", guard.Require(enums.VisitorView, c.FindByID))
	mux.Handle("GET /api/visits/{id}/photo", guard.Require(enums.VisitorView, c.Photo))
	mux.Handle("POST /api/visits/{id}/checkout", guard.Require(enums.VisitorUpdate, c.CheckOut))
}

func setupUsers(mux *http.ServeMux, guard middleware.Auth, c *userctl.Controller) {
	mux.Handle("GET /api/users", guard.Require(enums.UserView, c.FindAll))
	mux.Handle("POST /api/users", guard.Require(enums.UserCreate, c.Create))
	mux.Handle("PUT /api/users/{id}", guard.Require(enums.UserUpdate, c.Update))
	mux.Handle("DELETE /api/users/{id}", guard.Require(enums.UserDelete, c.Delete))
}

func setupRoles(mux *http.ServeMux, guard middleware.Auth, c *rolectl.Controller) {
	mux.Handle("GET /api/roles", guard.Require(enums.RoleView, c.FindAll))
	mux.Handle("GET /api/roles/options", guard.Require(enums.UserView, c.Options))
	mux.Handle("POST /api/roles", guard.Require(enums.RoleCreate, c.Create))
	mux.Handle("PUT /api/roles/{id}", guard.Require(enums.RoleUpdate, c.Update))
	mux.Handle("DELETE /api/roles/{id}", guard.Require(enums.RoleDelete, c.Delete))
}
