import { fiber } from './backend/fiber'
import { laravel } from './backend/laravel'

// Satu pengaturan untuk berpindah backend: VITE_BACKEND di berkas .env
// (nilai "fiber" atau "laravel"). Setelah diubah, restart `npm run dev`
// dan masuk ulang karena token kedua backend tidak saling berlaku.
const daftarBackend = {
  fiber: { ...fiber, baseURL: import.meta.env.VITE_API_FIBER },
  laravel: { ...laravel, baseURL: import.meta.env.VITE_API_LARAVEL },
}

export function pilihBackend(nama) {
  return daftarBackend[nama] ?? daftarBackend.fiber
}

export const backend = pilihBackend(import.meta.env.VITE_BACKEND)
