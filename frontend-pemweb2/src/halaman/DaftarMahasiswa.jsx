import { useEffect, useState } from 'react'
import { Link, useLocation } from 'react-router-dom'
import { ambilDaftarMahasiswa, hapusMahasiswa } from '../api/layananMahasiswa'
import { normalkanGalat } from '../api/galat'
import Kerangka from '../komponen/Kerangka'
import useTunda from '../komponen/useTunda'

export default function DaftarMahasiswa() {
  const lokasi = useLocation()
  const [daftar, setDaftar] = useState([])
  const [meta, setMeta] = useState(null)
  const [cari, setCari] = useState('')
  const cariTunda = useTunda(cari, 400)
  // Halaman dan kata kunci disimpan bersama agar satu perubahan = satu permintaan.
  const [kueri, setKueri] = useState({ cari: '', halaman: 1 })
  const [muatUlang, setMuatUlang] = useState(0)
  const [sedangMemuat, setSedangMemuat] = useState(false)
  const [idDihapus, setIdDihapus] = useState(null)
  const [pesanGalat, setPesanGalat] = useState('')
  const [pesanSukses, setPesanSukses] = useState(lokasi.state?.pesan ?? '')

  // Kata kunci yang sudah "tenang" selama 400 ms kembali ke halaman 1.
  useEffect(() => {
    setKueri((lama) => (lama.cari === cariTunda ? lama : { cari: cariTunda, halaman: 1 }))
  }, [cariTunda])

  useEffect(() => {
    let dibatalkan = false

    async function muatData() {
      setSedangMemuat(true)
      setPesanGalat('')
      try {
        const hasil = await ambilDaftarMahasiswa({
          halaman: kueri.halaman,
          cari: kueri.cari,
          perHalaman: 10,
        })
        if (!dibatalkan) {
          setDaftar(hasil.data)
          setMeta(hasil.meta)
        }
      } catch (galat) {
        if (!dibatalkan) {
          setPesanGalat(normalkanGalat(galat).pesan)
        }
      } finally {
        if (!dibatalkan) {
          setSedangMemuat(false)
        }
      }
    }

    muatData()

    return () => {
      dibatalkan = true
    }
  }, [kueri, muatUlang])

  async function tanganiHapus(mahasiswa) {
    const yakin = window.confirm(
      `Hapus mahasiswa ${mahasiswa.nama} (${mahasiswa.nim})?\nTindakan ini tidak dapat dibatalkan dari halaman ini.`,
    )
    if (!yakin) return

    setIdDihapus(mahasiswa.id)
    setPesanGalat('')
    setPesanSukses('')
    try {
      await hapusMahasiswa(mahasiswa.id)
      setPesanSukses(`Mahasiswa ${mahasiswa.nama} berhasil dihapus`)
      if (daftar.length === 1 && kueri.halaman > 1) {
        // Halaman terakhir menjadi kosong: mundur satu halaman.
        setKueri((lama) => ({ ...lama, halaman: lama.halaman - 1 }))
      } else {
        setMuatUlang((n) => n + 1)
      }
    } catch (galat) {
      setPesanGalat(normalkanGalat(galat).pesan)
    } finally {
      setIdDihapus(null)
    }
  }

  return (
    <Kerangka judul="Daftar Mahasiswa">
      <div style={{ display: 'flex', gap: 12, alignItems: 'center' }}>
        <input
          type="search"
          placeholder="Cari nama atau NIM"
          value={cari}
          onChange={(peristiwa) => setCari(peristiwa.target.value)}
        />
        <Link to="/mahasiswa/tambah">+ Tambah mahasiswa</Link>
      </div>

      {sedangMemuat && <p>Memuat data</p>}
      {pesanSukses && <p style={{ color: 'seagreen' }}>{pesanSukses}</p>}
      {pesanGalat && <p style={{ color: 'crimson' }}>{pesanGalat}</p>}
      {!sedangMemuat && !pesanGalat && daftar.length === 0 && <p>Data tidak ditemukan</p>}

      <table border="1" cellPadding="8" style={{ width: '100%', marginTop: 16 }}>
        <thead>
          <tr>
            <th>NIM</th>
            <th>Nama</th>
            <th>Angkatan</th>
            <th>IPK</th>
            <th>Aksi</th>
          </tr>
        </thead>
        <tbody>
          {daftar.map((mahasiswa) => (
            <tr key={mahasiswa.id}>
              <td>{mahasiswa.nim}</td>
              <td>{mahasiswa.nama}</td>
              <td>{mahasiswa.angkatan}</td>
              <td>{mahasiswa.ipk}</td>
              <td>
                <button
                  onClick={() => tanganiHapus(mahasiswa)}
                  disabled={idDihapus === mahasiswa.id}
                >
                  {idDihapus === mahasiswa.id ? 'Menghapus' : 'Hapus'}
                </button>
              </td>
            </tr>
          ))}
        </tbody>
      </table>

      {meta && (
        <div style={{ marginTop: 16 }}>
          <button
            onClick={() => setKueri((lama) => ({ ...lama, halaman: lama.halaman - 1 }))}
            disabled={meta.halaman <= 1}
          >
            Sebelumnya
          </button>
          <span style={{ margin: '0 12px' }}>
            Halaman {meta.halaman} dari {meta.totalHalaman}
          </span>
          <button
            onClick={() => setKueri((lama) => ({ ...lama, halaman: lama.halaman + 1 }))}
            disabled={meta.halaman >= meta.totalHalaman}
          >
            Berikutnya
          </button>
        </div>
      )}
    </Kerangka>
  )
}
