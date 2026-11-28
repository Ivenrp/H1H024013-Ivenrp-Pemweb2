package handler_test

import (
	"encoding/json"
	"io"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gofiber/fiber/v3"
)

// kirim mengirim satu permintaan JSON ke aplikasi uji dan mengembalikan
// kode status serta isi respons yang sudah di-decode (nil bila bukan JSON).
func kirim(t *testing.T, app *fiber.App, metode, jalur, isi string) (int, map[string]any) {
	t.Helper()

	permintaan := httptest.NewRequest(metode, jalur, strings.NewReader(isi))
	permintaan.Header.Set("Content-Type", "application/json")

	respons, err := app.Test(permintaan)
	if err != nil {
		t.Fatal(err)
	}
	defer respons.Body.Close()

	mentah, _ := io.ReadAll(respons.Body)

	var hasil map[string]any
	_ = json.Unmarshal(mentah, &hasil)

	return respons.StatusCode, hasil
}
