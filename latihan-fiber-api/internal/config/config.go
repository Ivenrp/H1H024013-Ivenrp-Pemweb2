package config

import (
	"os"
	"strconv"
	"strings"

	"github.com/joho/godotenv"
)

type Konfigurasi struct {
	NamaAplikasi string
	Port         string
	Lingkungan   string
	APIKey       string
	DbHost       string
	DbPort       string
	DbNama       string
	DbUser       string
	DbSandi      string
	JwtSecret    string
	JwtTtlMenit  int
	CorsOrigins  []string
	AdminEmail   string
	AdminSandi   string
}

func Muat() Konfigurasi {
	_ = godotenv.Load()

	ttl, err := strconv.Atoi(ambil("JWT_TTL_MENIT", "120"))
	if err != nil || ttl <= 0 {
		ttl = 120
	}

	return Konfigurasi{
		NamaAplikasi: ambil("APP_NAME", "Fiber API"),
		Port:         ambil("APP_PORT", "3000"),
		Lingkungan:   ambil("APP_ENV", "local"),
		APIKey:       ambil("API_KEY", ""),
		DbHost:       ambil("DB_HOST", "127.0.0.1"),
		DbPort:       ambil("DB_PORT", "3306"),
		DbNama:       ambil("DB_NAME", "pemweb2_fiber"),
		DbUser:       ambil("DB_USER", "root"),
		DbSandi:      ambil("DB_PASS", ""),
		JwtSecret:    ambil("JWT_SECRET", ""),
		JwtTtlMenit:  ttl,
		CorsOrigins: pisahDaftar(
			ambil("CORS_ORIGINS", "http://localhost:5173,http://127.0.0.1:5173"),
		),
		AdminEmail: ambil("ADMIN_EMAIL", "admin@pemweb2.test"),
		AdminSandi: ambil("ADMIN_PASSWORD", "Admin12345"),
	}
}

func ambil(kunci string, bawaan string) string {
	nilai := os.Getenv(kunci)

	if nilai == "" {
		return bawaan
	}

	return nilai
}

// pisahDaftar memecah nilai berpemisah koma menjadi irisan string tanpa spasi.
func pisahDaftar(nilai string) []string {
	hasil := []string{}

	for _, bagian := range strings.Split(nilai, ",") {
		bagian = strings.TrimSpace(bagian)

		if bagian != "" {
			hasil = append(hasil, bagian)
		}
	}

	return hasil
}
