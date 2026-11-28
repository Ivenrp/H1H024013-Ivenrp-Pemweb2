// Uji kontrak adapter dan normalisasi galat. Jalankan: npm test
import test from 'node:test'
import assert from 'node:assert/strict'
import { fiber } from '../src/api/backend/fiber.js'
import { laravel } from '../src/api/backend/laravel.js'
import { normalkanGalat, ambilGalatField } from '../src/api/galat.js'

const parameter = { halaman: 2, cari: 'ani', perHalaman: 10 }

test('Fiber: parameter daftar memakai "halaman"', () => {
  assert.deepEqual(fiber.parameterDaftar(parameter), { halaman: 2, cari: 'ani', per_halaman: 10 })
})

test('Laravel: parameter daftar memakai "page"', () => {
  assert.deepEqual(laravel.parameterDaftar(parameter), { page: 2, cari: 'ani', per_halaman: 10 })
})

test('body login: kata_sandi (Fiber) vs password (Laravel)', () => {
  assert.deepEqual(fiber.badanLogin('a@b.c', 'rahasia'), { email: 'a@b.c', kata_sandi: 'rahasia' })
  assert.deepEqual(laravel.badanLogin('a@b.c', 'rahasia'), { email: 'a@b.c', password: 'rahasia' })
})

test('meta daftar dinormalkan ke bentuk yang sama', () => {
  const dariFiber = fiber.normalkanDaftar({
    data: [{ id: 1 }],
    meta: { halaman: 2, per_halaman: 10, total: 25, total_halaman: 3 },
  })
  const dariLaravel = laravel.normalkanDaftar({
    data: [{ id: 1 }],
    meta: { current_page: 2, per_page: 10, total: 25, last_page: 3 },
  })
  assert.deepEqual(dariFiber, dariLaravel)
  assert.deepEqual(dariFiber.meta, { halaman: 2, totalHalaman: 3, total: 25 })
})

test('respons tanpa meta tidak membuat aplikasi error', () => {
  assert.deepEqual(fiber.normalkanDaftar({}), {
    data: [],
    meta: { halaman: 1, totalHalaman: 1, total: 0 },
  })
})

test('token diambil dari data.token', () => {
  assert.equal(fiber.ambilToken({ data: { token: 'abc' } }), 'abc')
  assert.equal(laravel.ambilToken({}), null)
})

test('galat validasi Fiber (field gaya Go) dapat dicari dengan nama snake_case', () => {
  const hasil = normalkanGalat({
    response: {
      status: 422,
      data: {
        sukses: false,
        pesan: 'Data yang dikirim tidak valid',
        galat: [
          { field: 'Nim', pesan: 'NIM harus diawali H dan diikuti angka' },
          { field: 'ProgramStudiID', pesan: 'Field ini wajib diisi' },
        ],
      },
    },
  })
  assert.equal(hasil.pesan, 'Data yang dikirim tidak valid')
  assert.equal(ambilGalatField(hasil.galatField, 'nim'), 'NIM harus diawali H dan diikuti angka')
  assert.equal(ambilGalatField(hasil.galatField, 'program_studi_id'), 'Field ini wajib diisi')
})

test('galat validasi Laravel (errors berisi larik)', () => {
  const hasil = normalkanGalat({
    response: { status: 422, data: { message: 'Data tidak valid', errors: { email: ['Email sudah dipakai'] } } },
  })
  assert.equal(hasil.pesan, 'Data tidak valid')
  assert.equal(ambilGalatField(hasil.galatField, 'email'), 'Email sudah dipakai')
})

test('tanpa respons (CORS/jaringan) -> pesan koneksi', () => {
  const hasil = normalkanGalat({ message: 'Network Error' })
  assert.equal(hasil.status, 0)
  assert.match(hasil.pesan, /Tidak dapat menghubungi server/)
})

test('galat 500 tanpa pesan -> pesan umum', () => {
  assert.equal(normalkanGalat({ response: { status: 500, data: '<html>' } }).pesan, 'Terjadi kesalahan pada server')
})
