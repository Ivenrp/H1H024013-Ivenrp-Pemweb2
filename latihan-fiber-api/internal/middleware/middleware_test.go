package middleware_test

import (
	"net/http/httptest"
	"testing"

	"github.com/gofiber/fiber/v3"

	"latihan-fiber-api/internal/auth"
	"latihan-fiber-api/internal/middleware"
)

const rahasia = "rahasia-uji-minimal-32-byte-aman-ya!!"

func ok(c fiber.Ctx) error { return c.SendStatus(200) }

func statusDari(t *testing.T, app *fiber.App, header map[string]string) int {
	t.Helper()

	permintaan := httptest.NewRequest("GET", "/uji", nil)
	for k, v := range header {
		permintaan.Header.Set(k, v)
	}

	respons, err := app.Test(permintaan)
	if err != nil {
		t.Fatal(err)
	}
	return respons.StatusCode
}

// Semua kasus di bawah ditolak sebelum middleware Autentikasi menyentuh basis data.
func TestAutentikasiMenolakTokenBermasalah(t *testing.T) {
	t.Setenv("JWT_SECRET", rahasia)

	app := fiber.New()
	app.Get("/uji", middleware.Autentikasi(), ok)

	kedaluwarsa, _ := auth.TerbitkanToken(1, "admin", rahasia, -1)
	rahasiaLain, _ := auth.TerbitkanToken(1, "admin", "rahasia-lain-yang-sama-panjangnya!!", 5)

	kasus := []struct {
		nama   string
		header map[string]string
	}{
		{"tanpa header", nil},
		{"skema bukan Bearer", map[string]string{"Authorization": "Token abc"}},
		{"Bearer tanpa token", map[string]string{"Authorization": "Bearer"}},
		{"token sampah", map[string]string{"Authorization": "Bearer sampah"}},
		{"token kedaluwarsa", map[string]string{"Authorization": "Bearer " + kedaluwarsa}},
		{"rahasia berbeda", map[string]string{"Authorization": "Bearer " + rahasiaLain}},
	}

	for _, k := range kasus {
		t.Run(k.nama, func(t *testing.T) {
			if status := statusDari(t, app, k.header); status != 401 {
				t.Errorf("status yang diharapkan 401, diperoleh %d", status)
			}
		})
	}
}

func aplikasiDenganPeran(peran string, izin ...string) *fiber.App {
	app := fiber.New()
	app.Get("/uji",
		func(c fiber.Ctx) error {
			if peran != "" {
				c.Locals("peran", peran)
			}
			return c.Next()
		},
		middleware.HanyaPeran(izin...),
		ok,
	)
	return app
}

func TestHanyaPeranMengizinkanPeranYangCocok(t *testing.T) {
	if status := statusDari(t, aplikasiDenganPeran("admin", "admin", "dosen"), nil); status != 200 {
		t.Errorf("admin seharusnya diizinkan, diperoleh %d", status)
	}
}

func TestHanyaPeranMenolakPeranLain(t *testing.T) {
	if status := statusDari(t, aplikasiDenganPeran("mahasiswa", "admin"), nil); status != 403 {
		t.Errorf("mahasiswa seharusnya 403, diperoleh %d", status)
	}
}

func TestHanyaPeranMenolakBilaPeranTidakDiketahui(t *testing.T) {
	if status := statusDari(t, aplikasiDenganPeran("", "admin"), nil); status != 403 {
		t.Errorf("peran kosong seharusnya 403, diperoleh %d", status)
	}
}

func TestKunciApi(t *testing.T) {
	t.Setenv("API_KEY", "kunci-uji")

	app := fiber.New()
	app.Get("/uji", middleware.KunciApi(), ok)

	kasus := []struct {
		nama    string
		header  map[string]string
		harapan int
	}{
		{"tanpa kunci", nil, 401},
		{"kunci salah", map[string]string{"X-Api-Key": "salah"}, 401},
		{"kunci benar", map[string]string{"X-Api-Key": "kunci-uji"}, 200},
	}

	for _, k := range kasus {
		t.Run(k.nama, func(t *testing.T) {
			if status := statusDari(t, app, k.header); status != k.harapan {
				t.Errorf("status yang diharapkan %d, diperoleh %d", k.harapan, status)
			}
		})
	}
}

func TestKunciApiKosongDiServerSelaluDitolak(t *testing.T) {
	t.Setenv("API_KEY", "")

	app := fiber.New()
	app.Get("/uji", middleware.KunciApi(), ok)

	if status := statusDari(t, app, map[string]string{"X-Api-Key": ""}); status != 401 {
		t.Errorf("API_KEY kosong di server seharusnya selalu 401, diperoleh %d", status)
	}
}
