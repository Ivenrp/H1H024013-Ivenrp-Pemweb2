# Pemweb II - Modul 9 (Integrasi Backend dan Frontend)

Isi: `latihan-fiber-api/` (backend Fiber, sudah diperbaiki), `frontend-pemweb2/` (React + Vite + Axios), `laravel-cors/` (konfigurasi CORS untuk Laravel).

## Menjalankan
1. MySQL aktif, salin `latihan-fiber-api/.env.example` ke `.env` bila belum ada (`.env` lama tetap dipakai; variabel baru punya nilai bawaan).
2. `cd latihan-fiber-api && go mod tidy && go run ./cmd/api`
   - Saat `APP_ENV=local` dan belum ada admin, akun dibuat otomatis: `admin@pemweb2.test` / `Admin12345` (ubah lewat `ADMIN_EMAIL` / `ADMIN_PASSWORD`).
3. `cd frontend-pemweb2 && npm install && npm run dev` lalu buka http://localhost:5173
4. Ganti backend: ubah `VITE_BACKEND` di `frontend-pemweb2/.env` (`fiber` atau `laravel`), restart `npm run dev`, login ulang.
5. Uji kontrak frontend: `npm test`

## Perubahan backend Fiber
- `cmd/api/main.go`: middleware CORS (origin dari `CORS_ORIGINS`) dipasang paling awal.
- `internal/router/router.go`: perbaikan bug `api.Group("", Autentikasi())` yang menjaga seluruh `/api/*` (lihat laporan).
- `internal/config`: `CorsOrigins`, seed admin lokal, `pisahDaftar`.
- Rute baru `GET /api/referensi/program-studi` (JWT) untuk dropdown formulir.
