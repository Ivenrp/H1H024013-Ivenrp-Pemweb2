import klien from './klien'
import { backend } from './konfigurasi'

// Parameter memakai bentuk internal: { halaman, cari, perHalaman }.
// Hasil dinormalkan menjadi { data, meta: { halaman, totalHalaman, total } }.
export async function ambilDaftarMahasiswa(parameter) {
  const respons = await klien.get('/mahasiswa', {
    params: backend.parameterDaftar(parameter),
  })
  return backend.normalkanDaftar(respons.data)
}

export async function ambilDetailMahasiswa(id) {
  const respons = await klien.get(`/mahasiswa/${id}`)
  return respons.data
}

export async function simpanMahasiswa(data) {
  const respons = await klien.post('/mahasiswa', data)
  return respons.data
}

export async function hapusMahasiswa(id) {
  const respons = await klien.delete(`/mahasiswa/${id}`)
  return respons.data
}

export async function ambilProgramStudi() {
  const respons = await klien.get(backend.jalurProgramStudi)
  return respons.data?.data ?? []
}
