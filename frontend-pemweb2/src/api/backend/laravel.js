// Adapter untuk backend Laravel (Modul 5).
// Kontrak mengikuti contoh pada modul: parameter page/cari/per_halaman,
// meta current_page/last_page, dan body login berisi field "password".

export const laravel = {
  nama: 'Laravel',
  jalurProgramStudi: '/program-studi',

  parameterDaftar({ halaman, cari, perHalaman }) {
    return { page: halaman, cari, per_halaman: perHalaman }
  },

  badanLogin(email, kataSandi) {
    return { email, password: kataSandi }
  },

  ambilToken(respons) {
    return respons?.data?.token ?? null
  },

  normalkanDaftar(respons) {
    const meta = respons?.meta ?? {}
    return {
      data: respons?.data ?? [],
      meta: {
        halaman: meta.current_page ?? 1,
        totalHalaman: meta.last_page ?? 1,
        total: meta.total ?? 0,
      },
    }
  },
}
