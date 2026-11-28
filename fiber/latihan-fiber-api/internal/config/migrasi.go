package config

import (
	"log"

	"golang.org/x/crypto/bcrypt"

	"latihan-fiber-api/internal/model"
)

func Migrasi() {
	err := DB.AutoMigrate(
		&model.ProgramStudi{},
		&model.Mahasiswa{},
		&model.Matakuliah{},
		&model.Pengguna{},
		&model.TokenDiblokir{},
	)

	if err != nil {
		log.Fatal("Gagal menjalankan migrasi: ", err)
	}

	log.Println("Migrasi selesai")
}

func DataAwal() {
	var jumlah int64

	DB.Model(&model.ProgramStudi{}).Count(&jumlah)

	if jumlah > 0 {
		return
	}

	daftar := []model.ProgramStudi{
		{
			Kode:    "TK",
			Nama:    "Teknik Komputer",
			Jenjang: "S1",
		},
		{
			Kode:    "IF",
			Nama:    "Informatika",
			Jenjang: "S1",
		},
		{
			Kode:    "TE",
			Nama:    "Teknik Elektro",
			Jenjang: "S1",
		},
	}

	if err := DB.Create(&daftar).Error; err != nil {
		log.Fatal("Gagal membuat data awal: ", err)
	}

	log.Println("Data awal program studi dibuat")
}

// DataAdmin membuat akun admin awal khusus lingkungan lokal agar frontend
// dapat menguji tambah dan hapus mahasiswa (hanya peran admin yang boleh
// menghapus). Dilewati bila sudah ada admin atau APP_ENV bukan "local".
func DataAdmin(konf Konfigurasi) {
	if konf.Lingkungan != "local" {
		return
	}

	var jumlah int64

	DB.Model(&model.Pengguna{}).Where("peran = ?", "admin").Count(&jumlah)

	if jumlah > 0 {
		return
	}

	hash, err := bcrypt.GenerateFromPassword(
		[]byte(konf.AdminSandi),
		bcrypt.DefaultCost,
	)
	if err != nil {
		log.Println("Gagal membuat hash admin awal: ", err)
		return
	}

	admin := model.Pengguna{
		Nama:      "Administrator",
		Email:     konf.AdminEmail,
		KataSandi: string(hash),
		Peran:     "admin",
	}

	if err := DB.Create(&admin).Error; err != nil {
		log.Println("Gagal membuat akun admin awal: ", err)
		return
	}

	log.Println("Akun admin awal (lokal) dibuat: ", konf.AdminEmail)
}
