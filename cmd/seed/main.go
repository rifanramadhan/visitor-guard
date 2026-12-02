package main

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"image"
	"image/color"
	"image/draw"
	"image/png"
	"log/slog"
	"os"
	"testing/fstest"
	"time"

	"visitor-guard/config"
	userdto "visitor-guard/internal/dto/user"
	"visitor-guard/internal/enums"
	user "visitor-guard/internal/models/user"
	visit "visitor-guard/internal/models/visit"
	userrepo "visitor-guard/internal/repositories/user"
	visitrepo "visitor-guard/internal/repositories/visit"
	"visitor-guard/internal/routes"
	"visitor-guard/internal/utils/database"
	"visitor-guard/internal/utils/photo"
)

var users = []userdto.SaveRequest{
	{Username: "superadmin", Email: "superadmin@example.test", Name: "Super Admin Demo", RoleID: 1},
	{Username: "admin", Email: "admin@example.test", Name: "Admin Operasional Demo", RoleID: 2},
	{Username: "resepsionis", Email: "resepsionis@example.test", Name: "Resepsionis Demo", RoleID: 3},
	{Username: "auditor", Email: "auditor@example.test", Name: "Auditor Demo", RoleID: 4},
}

var categories = []string{enums.CategoryRegular, enums.CategoryVendor, enums.CategoryDataCenter}

func main() {
	if err := run(context.Background()); err != nil {
		slog.Error("seed failed", "error", err)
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
	n, err := userrepo.NewRepository(conn).Count(ctx)
	if err != nil {
		return err
	}
	if n > 0 {
		return errors.New("database already has users, seed only runs on an empty database")
	}
	app, err := routes.New(conn, cfg, fstest.MapFS{}, time.Now)
	if err != nil {
		return err
	}
	verifierID, err := seedUsers(ctx, app)
	if err != nil {
		return err
	}
	return seedVisits(ctx, visitrepo.NewRepository(conn), cfg.PhotoDir(), verifierID)
}

func seedUsers(ctx context.Context, app *routes.App) (verifierID int64, err error) {
	for _, u := range users {
		u.Password, u.Active = os.Getenv("VG_SEED_PASSWORD"), true
		id, err := app.Users.Create(ctx, user.System(), u)
		if err != nil {
			return 0, fmt.Errorf("create %s, VG_SEED_PASSWORD must be 12-72 characters: %w", u.Username, err)
		}
		if u.RoleID == 3 {
			verifierID = id
		}
	}
	return verifierID, nil
}

func seedVisits(ctx context.Context, repo visitrepo.Repository, photoDir string, verifierID int64) error {
	for i := range 24 {
		name, err := photo.Save(photoDir, samplePhoto())
		if err != nil {
			return err
		}
		checkedIn := time.Now().Add(-time.Duration(i*5+1) * time.Hour)
		v := visit.Visit{
			DocumentType: enums.DocumentKTP, IdentityNumber: fmt.Sprintf("999999%010d", i+1),
			Name: fmt.Sprintf("Tamu Contoh %02d", i+1), Category: categories[i%len(categories)],
			Company: "PT Contoh", Host: "PIC Contoh", Purpose: "Data contoh dari seed",
			Photo: name, VerifierID: verifierID, CheckedInAt: database.Timestamp(checkedIn),
		}
		created, err := repo.Create(ctx, v, user.System().Entry("check_in", "visit", 0))
		if err != nil {
			return err
		}
		if i < 5 {
			continue
		}
		err = repo.CheckOut(ctx, created.ID, verifierID, checkedIn.Add(90*time.Minute), user.System().Entry("check_out", "visit", created.ID))
		if err != nil {
			return err
		}
	}
	return nil
}

func samplePhoto() []byte {
	img := image.NewRGBA(image.Rect(0, 0, 428, 270))
	draw.Draw(img, img.Bounds(), image.NewUniform(color.RGBA{0xbf, 0xd4, 0xf5, 0xff}), image.Point{}, draw.Src)
	var out bytes.Buffer
	png.Encode(&out, img)
	return out.Bytes()
}
