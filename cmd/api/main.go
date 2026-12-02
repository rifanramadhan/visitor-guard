package main

import (
	"context"
	"fmt"
	"io/fs"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"visitor-guard/config"
	userdto "visitor-guard/internal/dto/user"
	"visitor-guard/internal/routes"
	"visitor-guard/web"
)

func main() {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	if err := run(ctx); err != nil {
		slog.Error("server stopped", "error", err)
		os.Exit(1)
	}
}

func run(ctx context.Context) error {
	cfg := config.Load()
	conn, err := config.ConnectDB(ctx, cfg.DataDir)
	if err != nil {
		return err
	}
	defer conn.Close()
	dist, err := fs.Sub(web.Dist, "dist")
	if err != nil {
		return err
	}
	app, err := routes.New(conn, cfg, dist, time.Now)
	if err != nil {
		return err
	}
	admin := userdto.SaveRequest{
		Username: os.Getenv("VG_ADMIN_USERNAME"),
		Email:    os.Getenv("VG_ADMIN_EMAIL"),
		Name:     os.Getenv("VG_ADMIN_NAME"),
		Password: os.Getenv("VG_ADMIN_PASSWORD"),
	}
	if err := app.EnsureAdmin(ctx, admin); err != nil {
		return fmt.Errorf("database has no user, run make seed or set VG_ADMIN_USERNAME, VG_ADMIN_EMAIL, VG_ADMIN_NAME, VG_ADMIN_PASSWORD (12-72 characters): %w", err)
	}
	return serve(ctx, cfg.Addr, app.Handler)
}

func serve(ctx context.Context, addr string, handler http.Handler) error {
	server := &http.Server{
		Addr: addr, Handler: handler,
		ReadTimeout: 30 * time.Second, WriteTimeout: time.Minute, IdleTimeout: time.Minute,
	}
	failed := make(chan error, 1)
	go func() { failed <- server.ListenAndServe() }()
	slog.Info("listening", "addr", addr)
	select {
	case err := <-failed:
		return err
	case <-ctx.Done():
	}
	shutdown, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	return server.Shutdown(shutdown)
}
