// Adapter untuk backend Fiber (Modul 8).
// Menerjemahkan kontrak API Fiber menjadi bentuk internal yang dipakai frontend.

export const fiber = {
  nama: 'Fiber',
  jalurProgramStudi: '/referensi/program-studi',

  // Bentuk internal -> parameter query Fiber.
  parameterDaftar({ halaman, cari, perHalaman }) {
    return { halaman, cari, per_halaman: perHalaman }
  },

  // Bentuk internal -> body login Fiber.
  badanLogin(email, kataSandi) {
    return { email, kata_sandi: kataSandi }
  },

  // Respons login Fiber -> token.
  ambilToken(respons) {
    return respons?.data?.token ?? null
  },

  // Respons daftar Fiber -> { data, meta } internal.
  normalkanDaftar(respons) {
    const meta = respons?.meta ?? {}
    return {
      data: respons?.data ?? [],
      meta: {
        halaman: meta.halaman ?? 1,
        totalHalaman: meta.total_halaman ?? 1,
        total: meta.total ?? 0,
      },
    }
  },
}
