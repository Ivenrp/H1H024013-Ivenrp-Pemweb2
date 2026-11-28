package router_test

import (
	"net/http/httptest"
	"testing"

	"github.com/gofiber/fiber/v3"

	"latihan-fiber-api/internal/router"
)

func aplikasiUji(t *testing.T) *fiber.App {
	t.Helper()

	t.Setenv("JWT_SECRET", "rahasia-uji-minimal-32-byte-aman-ya!!")
	t.Setenv("API_KEY", "kunci-uji")

	app := fiber.New()
	router.Daftarkan(app)
	return app
}

func status(t *testing.T, app *fiber.App, metode, jalur string) int {
	t.Helper()

	respons, err := app.Test(httptest.NewRequest(metode, jalur, nil))
	if err != nil {
		t.Fatal(err)
	}
	return respons.StatusCode
}

// Regresi bug Modul 9: Group("", Autentikasi()) pernah ikut menjaga /api/status.
func TestStatusTerbukaTanpaToken(t *testing.T) {
	if s := status(t, aplikasiUji(t), "GET", "/api/status"); s != 200 {
		t.Errorf("/api/status seharusnya terbuka (200), diperoleh %d", s)
	}
}

func TestRuteJwtMenolakTanpaToken(t *testing.T) {
	app := aplikasiUji(t)

	rute := []struct{ metode, jalur string }{
		{"GET", "/api/auth/profil"},
		{"POST", "/api/auth/segarkan"},
		{"POST", "/api/auth/logout"},
		{"GET", "/api/referensi/program-studi"},
		{"GET", "/api/mahasiswa"},
		{"GET", "/api/mahasiswa/1"},
		{"GET", "/api/mahasiswa/nim/H1025001"},
		{"POST", "/api/mahasiswa"},
		{"PUT", "/api/mahasiswa/1"},
		{"DELETE", "/api/mahasiswa/1"},
		{"PATCH", "/api/mahasiswa/1/pulihkan"},
	}

	for _, r := range rute {
		t.Run(r.metode+" "+r.jalur, func(t *testing.T) {
			if s := status(t, app, r.metode, r.jalur); s != 401 {
				t.Errorf("status yang diharapkan 401, diperoleh %d", s)
			}
		})
	}
}

func TestRuteApiKeyMenolakTanpaKunci(t *testing.T) {
	app := aplikasiUji(t)

	rute := []struct{ metode, jalur string }{
		{"GET", "/api/matakuliah"},
		{"POST", "/api/matakuliah"},
		{"GET", "/api/matakuliah/1"},
		{"PUT", "/api/matakuliah/1"},
		{"DELETE", "/api/matakuliah/1"},
		{"GET", "/api/program-studi"},
	}

	for _, r := range rute {
		t.Run(r.metode+" "+r.jalur, func(t *testing.T) {
			if s := status(t, app, r.metode, r.jalur); s != 401 {
				t.Errorf("status yang diharapkan 401, diperoleh %d", s)
			}
		})
	}
}

func TestLoginTerbukaTetapiMemvalidasiBody(t *testing.T) {
	respons, err := aplikasiUji(t).Test(httptest.NewRequest("POST", "/api/auth/login", nil))
	if err != nil {
		t.Fatal(err)
	}

	// Rute login tidak boleh dijaga autentikasi: hasilnya 400/422, bukan 401.
	if respons.StatusCode == 401 {
		t.Error("/api/auth/login tidak boleh meminta token")
	}
}
