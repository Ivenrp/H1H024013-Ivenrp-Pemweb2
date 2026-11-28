# Pemweb II - Modul 10 (Dokumentasi, Pengujian, dan Deployment API)

Tambahan di atas hasil Modul 9:

| Berkas | Fungsi |
|---|---|
| `openapi.yaml` | Kontrak seluruh endpoint Fiber (20 operasi, 14 path) |
| `latihan-fiber-api/internal/**/**_test.go` | Pengujian otomatis Go (tanpa perlu MySQL) |
| `laravel-tests/` | Templat pengujian Laravel + `.env.testing.example` (belum diuji, proyek Laravel tidak ada di zip) |
| `deploy/` | Skrip build, unit systemd, konfigurasi Nginx, contoh `.env` produksi |
| `.github/workflows/uji.yml` | CI: `go vet` + `go test` dan `npm test` |

## Menjalankan pengujian
```
cd latihan-fiber-api
go test ./... -cover
```
Pengujian hanya memakai kasus yang ditolak sebelum menyentuh basis data (401, 400, 422, 403), jadi MySQL tidak perlu aktif.

## Melihat dokumentasi
Buka `openapi.yaml` di editor Swagger daring atau ekstensi OpenAPI di VS Code.

## Deployment singkat
1. `bash deploy/build.sh` lalu unggah `bin/api` ke `/var/www/pemweb2-api/bin/`.
2. Isi `/var/www/pemweb2-api/.env` dari `deploy/.env.production.example`.
3. Salin `deploy/pemweb2-api.service` ke `/etc/systemd/system/`, lalu `sudo systemctl daemon-reload && sudo systemctl enable --now pemweb2-api`.
4. Salin `deploy/nginx-pemweb2.conf` ke `/etc/nginx/sites-available/pemweb2`, aktifkan, `sudo nginx -t && sudo systemctl reload nginx`.
5. Frontend: isi `.env` dari `deploy/.env.production.frontend.example`, `npm run build`, salin `dist/` ke `/var/www/pemweb2-frontend/dist`.
