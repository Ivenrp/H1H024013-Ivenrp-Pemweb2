package validasi_test

import (
	"testing"

	"latihan-fiber-api/internal/validasi"
)

type contoh struct {
	Nim   string  `validate:"required,min=5,max=20,nim_h"`
	Email string  `validate:"required,email"`
	Ipk   float64 `validate:"gte=0,lte=4"`
}

func cariPesan(daftar []validasi.PesanGalat, field string) string {
	for _, g := range daftar {
		if g.Field == field {
			return g.Pesan
		}
	}
	return ""
}

func TestPeriksaDataValid(t *testing.T) {
	if galat := validasi.Periksa(contoh{Nim: "H1025001", Email: "a@b.test", Ipk: 3.5}); galat != nil {
		t.Errorf("data valid seharusnya tanpa galat, diperoleh %v", galat)
	}
}

func TestPeriksaNimHarusDiawaliH(t *testing.T) {
	galat := validasi.Periksa(contoh{Nim: "A1025001", Email: "a@b.test", Ipk: 3})
	if got := cariPesan(galat, "Nim"); got != "NIM harus diawali H dan diikuti angka" {
		t.Errorf("pesan NIM tidak sesuai: %q", got)
	}
}

func TestPeriksaEmailTidakValid(t *testing.T) {
	galat := validasi.Periksa(contoh{Nim: "H1025001", Email: "bukan-email", Ipk: 3})
	if got := cariPesan(galat, "Email"); got != "Format email tidak valid" {
		t.Errorf("pesan email tidak sesuai: %q", got)
	}
}

func TestPeriksaIpkDiLuarBatas(t *testing.T) {
	galat := validasi.Periksa(contoh{Nim: "H1025001", Email: "a@b.test", Ipk: 4.5})
	if got := cariPesan(galat, "Ipk"); got != "Nilai tidak boleh lebih dari 4" {
		t.Errorf("pesan IPK tidak sesuai: %q", got)
	}
}

func TestPeriksaFieldWajibKosong(t *testing.T) {
	galat := validasi.Periksa(contoh{})
	if got := cariPesan(galat, "Nim"); got != "Field ini wajib diisi" {
		t.Errorf("pesan wajib isi tidak sesuai: %q", got)
	}
}
