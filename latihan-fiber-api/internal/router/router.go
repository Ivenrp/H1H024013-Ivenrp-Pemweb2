package router

import (
	"github.com/gofiber/fiber/v3"

	"latihan-fiber-api/internal/handler"
	"latihan-fiber-api/internal/middleware"
)

func Daftarkan(app *fiber.App) {
	api := app.Group("/api")

	// Middleware dipasang per rute (bukan lewat api.Group("", mw)) karena
	// Group dengan handler mendaftarkan Use pada seluruh prefiks /api sehingga
	// ikut menjaga rute lain, termasuk rute Modul 7 yang memakai API Key.
	autentikasi := middleware.Autentikasi()
	kunciApi := middleware.KunciApi()
	tulis := middleware.HanyaPeran("admin", "dosen")
	hanyaAdmin := middleware.HanyaPeran("admin")

	api.Get("/status", func(c fiber.Ctx) error {
		return c.JSON(fiber.Map{"sukses": true, "pesan": "API Fiber aktif"})
	})

	auth := api.Group("/auth")
	auth.Post("/registrasi", handler.Registrasi)
	auth.Post("/login", handler.Login)
	auth.Get("/profil", autentikasi, handler.Profil)
	auth.Post("/segarkan", autentikasi, handler.SegarkanToken)
	auth.Post("/logout", autentikasi, handler.Logout)

	// Rujukan untuk formulir frontend (Modul 9), cukup memakai JWT.
	api.Get("/referensi/program-studi", autentikasi, handler.DaftarProgramStudi)

	mahasiswa := api.Group("/mahasiswa")
	mahasiswa.Get("/", autentikasi, handler.DaftarMahasiswa)
	mahasiswa.Get("/nim/:nim", autentikasi, handler.CariMahasiswaByNIM)
	mahasiswa.Get("/:id", autentikasi, handler.DetailMahasiswa)
	mahasiswa.Post("/", autentikasi, tulis, handler.BuatMahasiswa)
	mahasiswa.Put("/:id", autentikasi, tulis, handler.PerbaruiMahasiswa)
	mahasiswa.Delete("/:id", autentikasi, hanyaAdmin, handler.HapusMahasiswa)
	mahasiswa.Patch("/:id/pulihkan", autentikasi, hanyaAdmin, handler.PulihkanMahasiswa)

	// Modul 7 tetap berfungsi dengan API Key seperti sebelumnya.
	matakuliah := api.Group("/matakuliah")
	matakuliah.Get("/", kunciApi, handler.DaftarMatakuliah)
	matakuliah.Post("/", kunciApi, handler.BuatMatakuliah)
	matakuliah.Get("/:id", kunciApi, handler.DetailMatakuliah)
	matakuliah.Put("/:id", kunciApi, handler.PerbaruiMatakuliah)
	matakuliah.Delete("/:id", kunciApi, handler.HapusMatakuliah)
	api.Get("/program-studi", kunciApi, handler.DaftarProgramStudi)
}
