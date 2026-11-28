package auth_test

import (
	"testing"

	"latihan-fiber-api/internal/auth"
)

const rahasiaUji = "rahasia-uji-minimal-32-byte-aman-ya!!"

func TestTokenBolehDiperiksaKembali(t *testing.T) {
	token, err := auth.TerbitkanToken(7, "admin", rahasiaUji, 5)
	if err != nil {
		t.Fatal(err)
	}

	klaim, err := auth.PeriksaToken(token, rahasiaUji)
	if err != nil {
		t.Fatalf("token yang baru terbit seharusnya valid: %v", err)
	}

	if klaim.Subject != "7" {
		t.Errorf("subject yang diharapkan 7, diperoleh %s", klaim.Subject)
	}
	if klaim.Peran != "admin" {
		t.Errorf("peran yang diharapkan admin, diperoleh %s", klaim.Peran)
	}
	if klaim.ID == "" {
		t.Error("ID token (jti) tidak boleh kosong karena dipakai untuk logout")
	}
}

func TestTokenDitolakBilaRahasiaBerbeda(t *testing.T) {
	token, err := auth.TerbitkanToken(1, "mahasiswa", rahasiaUji, 5)
	if err != nil {
		t.Fatal(err)
	}

	if _, err := auth.PeriksaToken(token, "rahasia-lain-yang-tidak-sama-sekali"); err == nil {
		t.Error("token dengan rahasia berbeda seharusnya ditolak")
	}
}

func TestTokenKedaluwarsaDitolak(t *testing.T) {
	token, err := auth.TerbitkanToken(1, "mahasiswa", rahasiaUji, -1)
	if err != nil {
		t.Fatal(err)
	}

	if _, err := auth.PeriksaToken(token, rahasiaUji); err == nil {
		t.Error("token kedaluwarsa seharusnya ditolak")
	}
}

func TestTokenSampahDitolak(t *testing.T) {
	if _, err := auth.PeriksaToken("bukan-token", rahasiaUji); err == nil {
		t.Error("string sembarang seharusnya ditolak")
	}
}

func TestSetiapTokenPunyaIdBerbeda(t *testing.T) {
	a, _ := auth.TerbitkanToken(1, "admin", rahasiaUji, 5)
	b, _ := auth.TerbitkanToken(1, "admin", rahasiaUji, 5)

	ka, errA := auth.PeriksaToken(a, rahasiaUji)
	kb, errB := auth.PeriksaToken(b, rahasiaUji)
	if errA != nil || errB != nil {
		t.Fatal("kedua token seharusnya valid")
	}

	if ka.ID == kb.ID {
		t.Error("ID token harus unik agar logout hanya mencabut satu token")
	}
}
