package handler_test

import (
	"testing"

	"github.com/gofiber/fiber/v3"

	"latihan-fiber-api/internal/handler"
)

func TestRegistrasiDataTidakValid(t *testing.T) {
	app := fiber.New()
	app.Post("/api/auth/registrasi", handler.Registrasi)

	badan := `{"nama":"Eko Saputra","email":"bukan-email","kata_sandi":"pendek"}`

	status, isi := kirim(t, app, "POST", "/api/auth/registrasi", badan)
	if status != 422 {
		t.Fatalf("status yang diharapkan 422, diperoleh %d", status)
	}

	galat, ok := isi["galat"].([]any)
	if !ok || len(galat) < 2 {
		t.Errorf("email dan kata sandi seharusnya sama-sama ditolak, diperoleh %v", isi["galat"])
	}
}

func TestRegistrasiBodyRusak(t *testing.T) {
	app := fiber.New()
	app.Post("/api/auth/registrasi", handler.Registrasi)

	status, _ := kirim(t, app, "POST", "/api/auth/registrasi", "bukan json")
	if status != 400 {
		t.Errorf("status yang diharapkan 400, diperoleh %d", status)
	}
}

func TestLoginTanpaKataSandi(t *testing.T) {
	app := fiber.New()
	app.Post("/api/auth/login", handler.Login)

	status, _ := kirim(t, app, "POST", "/api/auth/login", `{"email":"a@b.test"}`)
	if status != 422 {
		t.Errorf("status yang diharapkan 422, diperoleh %d", status)
	}
}
