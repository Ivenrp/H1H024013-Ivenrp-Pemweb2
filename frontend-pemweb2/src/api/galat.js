// Menyeragamkan galat dari kedua backend menjadi { pesan, galatField, status }.
//   Fiber   : { pesan, galat: [{ field, pesan }] }
//   Laravel : { message | pesan, errors: { field: [pesan, ...] } }

// Fiber mengirim nama field Go ("Nim", "ProgramStudiID") sedangkan Laravel memakai
// snake_case ("program_studi_id"). Kunci disamakan agar keduanya bisa dicari dengan
// nama yang sama, misalnya ambilGalatField(galatField, 'program_studi_id').
export function kunciField(nama) {
  return String(nama).toLowerCase().replace(/[^a-z0-9]/g, '')
}

export function ambilGalatField(galatField, nama) {
  return galatField[kunciField(nama)] ?? ''
}

export function normalkanGalat(galat) {
  if (!galat.response) {
    return {
      pesan: 'Tidak dapat menghubungi server. Periksa koneksi, alamat API, atau konfigurasi CORS.',
      galatField: {},
      status: 0,
    }
  }

  const { status, data } = galat.response
  const isi = data && typeof data === 'object' ? data : {}
  const galatField = {}

  if (Array.isArray(isi.galat)) {
    for (const item of isi.galat) {
      if (item?.field) galatField[kunciField(item.field)] = item.pesan
    }
  } else if (isi.errors && typeof isi.errors === 'object') {
    for (const [field, pesan] of Object.entries(isi.errors)) {
      galatField[kunciField(field)] = Array.isArray(pesan) ? pesan[0] : String(pesan)
    }
  }

  let pesan = isi.pesan ?? isi.message
  if (!pesan) {
    pesan = status >= 500 ? 'Terjadi kesalahan pada server' : 'Permintaan gagal diproses'
  }

  return { pesan, galatField, status }
}
