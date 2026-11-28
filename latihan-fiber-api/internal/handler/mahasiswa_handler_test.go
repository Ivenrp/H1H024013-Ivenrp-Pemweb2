package handler_test

import (
	"net/http/httptest"
	"testing"

	"github.com/gofiber/fiber/v3"

	"latihan-fiber-api/internal/handler"
)

func TestStatusEndpoint(t *testing.T) {
	app := fiber.New()
	app.Get("/api/status", func(c fiber.Ctx) error {
		return c.JSON(fiber.Map{"sukses": true})
	})

	permintaan := httptest.NewRequest("GET", "/api/status", nil)
	respons, err := app.Test(permintaan)
	if err != nil {
		t.Fatal(err)
	}

	if respons.StatusCode != 200 {
		t.Errorf("status yang diharapkan 200, diperoleh %d", respons.StatusCode)
	}
}

func TestDetailMahasiswaIdBukanAngka(t *testing.T) {
	app := fiber.New()
	app.Get("/api/mahasiswa/:id", handler.DetailMahasiswa)

	permintaan := httptest.NewRequest("GET", "/api/mahasiswa/abc", nil)
	respons, err := app.Test(permintaan)
	if err != nil {
		t.Fatal(err)
	}

	if respons.StatusCode != 400 {
		t.Errorf("status yang diharapkan 400, diperoleh %d", respons.StatusCode)
	}
}

// Seluruh handler berparameter :id harus menolak ID yang bukan angka positif
// sebelum menyentuh basis data (sehingga aman diuji tanpa MySQL).
func TestHandlerMahasiswaMenolakIdTidakValid(t *testing.T) {
	app := fiber.New()
	app.Get("/api/mahasiswa/:id", handler.DetailMahasiswa)
	app.Put("/api/mahasiswa/:id", handler.PerbaruiMahasiswa)
	app.Delete("/api/mahasiswa/:id", handler.HapusMahasiswa)
	app.Patch("/api/mahasiswa/:id/pulihkan", handler.PulihkanMahasiswa)

	kasus := []struct {
		nama, metode, jalur string
	}{
		{"detail id huruf", "GET", "/api/mahasiswa/abc"},
		{"detail id nol", "GET", "/api/mahasiswa/0"},
		{"detail id negatif", "GET", "/api/mahasiswa/-1"},
		{"ubah id huruf", "PUT", "/api/mahasiswa/abc"},
		{"hapus id huruf", "DELETE", "/api/mahasiswa/abc"},
		{"pulihkan id nol", "PATCH", "/api/mahasiswa/0/pulihkan"},
	}

	for _, k := range kasus {
		t.Run(k.nama, func(t *testing.T) {
			status, _ := kirim(t, app, k.metode, k.jalur, "{}")
			if status != 400 {
				t.Errorf("status yang diharapkan 400, diperoleh %d", status)
			}
		})
	}
}

func TestBuatMahasiswaBodyRusak(t *testing.T) {
	app := fiber.New()
	app.Post("/api/mahasiswa", handler.BuatMahasiswa)

	status, _ := kirim(t, app, "POST", "/api/mahasiswa", "{rusak")
	if status != 400 {
		t.Errorf("status yang diharapkan 400, diperoleh %d", status)
	}
}

func TestBuatMahasiswaDataTidakValid(t *testing.T) {
	app := fiber.New()
	app.Post("/api/mahasiswa", handler.BuatMahasiswa)

	status, isi := kirim(t, app, "POST", "/api/mahasiswa", `{"nama":"Ab"}`)
	if status != 422 {
		t.Fatalf("status yang diharapkan 422, diperoleh %d", status)
	}

	if isi["sukses"] != false {
		t.Errorf("sukses seharusnya false, diperoleh %v", isi["sukses"])
	}

	galat, ok := isi["galat"].([]any)
	if !ok || len(galat) == 0 {
		t.Errorf("daftar galat validasi seharusnya terisi, diperoleh %v", isi["galat"])
	}
}

func TestBuatMahasiswaNimTanpaHuruf(t *testing.T) {
	app := fiber.New()
	app.Post("/api/mahasiswa", handler.BuatMahasiswa)

	badan := `{"program_studi_id":1,"nim":"12345678","nama":"Gita Permata",` +
		`"email":"gita@example.com","angkatan":2025,"ipk":3.7}`

	status, _ := kirim(t, app, "POST", "/api/mahasiswa", badan)
	if status != 422 {
		t.Errorf("NIM tanpa awalan H seharusnya 422, diperoleh %d", status)
	}
}
