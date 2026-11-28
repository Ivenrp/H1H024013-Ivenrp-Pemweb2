package config

import (
	"reflect"
	"testing"
)

func TestPisahDaftar(t *testing.T) {
	hasil := pisahDaftar(" http://a.test , ,http://b.test,")
	harapan := []string{"http://a.test", "http://b.test"}

	if !reflect.DeepEqual(hasil, harapan) {
		t.Errorf("diharapkan %v, diperoleh %v", harapan, hasil)
	}
}

func TestPisahDaftarKosong(t *testing.T) {
	if hasil := pisahDaftar(""); len(hasil) != 0 {
		t.Errorf("daftar kosong diharapkan, diperoleh %v", hasil)
	}
}

func TestMuatTtlTidakValidKembaliKeBawaan(t *testing.T) {
	for _, nilai := range []string{"abc", "-5", "0"} {
		t.Setenv("JWT_TTL_MENIT", nilai)

		if ttl := Muat().JwtTtlMenit; ttl != 120 {
			t.Errorf("JWT_TTL_MENIT=%q seharusnya kembali ke 120, diperoleh %d", nilai, ttl)
		}
	}
}

func TestMuatMembacaLingkungan(t *testing.T) {
	t.Setenv("JWT_TTL_MENIT", "30")
	t.Setenv("CORS_ORIGINS", "https://app.contoh.ac.id")
	t.Setenv("APP_ENV", "production")

	konf := Muat()

	if konf.JwtTtlMenit != 30 {
		t.Errorf("TTL yang diharapkan 30, diperoleh %d", konf.JwtTtlMenit)
	}
	if konf.Lingkungan != "production" {
		t.Errorf("lingkungan yang diharapkan production, diperoleh %s", konf.Lingkungan)
	}
	if !reflect.DeepEqual(konf.CorsOrigins, []string{"https://app.contoh.ac.id"}) {
		t.Errorf("origin CORS tidak sesuai: %v", konf.CorsOrigins)
	}
}
