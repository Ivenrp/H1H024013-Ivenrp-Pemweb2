import { useEffect, useState } from 'react'
import { Link, useNavigate } from 'react-router-dom'
import { ambilProgramStudi, simpanMahasiswa } from '../api/layananMahasiswa'
import { ambilGalatField, normalkanGalat } from '../api/galat'
import Kerangka from '../komponen/Kerangka'

const awal = {
  program_studi_id: '',
  nim: '',
  nama: '',
  email: '',
  angkatan: '',
  ipk: '',
  aktif: true,
}

export default function FormMahasiswa() {
  const [isian, setIsian] = useState(awal)
  const [programStudi, setProgramStudi] = useState([])
  const [programStudiGagal, setProgramStudiGagal] = useState(false)
  const [galatField, setGalatField] = useState({})
  const [pesanGalat, setPesanGalat] = useState('')
  const [sedangMenyimpan, setSedangMenyimpan] = useState(false)
  const navigasi = useNavigate()

  useEffect(() => {
    let dibatalkan = false
    ambilProgramStudi()
      .then((hasil) => {
        if (!dibatalkan) setProgramStudi(hasil)
      })
      .catch(() => {
        if (!dibatalkan) setProgramStudiGagal(true)
      })
    return () => {
      dibatalkan = true
    }
  }, [])

  function ubah(nama, nilai) {
    setIsian((lama) => ({ ...lama, [nama]: nilai }))
  }

  async function tanganiKirim(peristiwa) {
    peristiwa.preventDefault()
    setPesanGalat('')
    setGalatField({})
    setSedangMenyimpan(true)

    // Angka dikirim sebagai number; validasi sebenarnya tetap dilakukan server.
    const muatan = {
      program_studi_id: Number(isian.program_studi_id),
      nim: isian.nim.trim(),
      nama: isian.nama.trim(),
      email: isian.email.trim(),
      angkatan: Number(isian.angkatan),
      ipk: Number(isian.ipk),
      aktif: isian.aktif,
    }

    try {
      await simpanMahasiswa(muatan)
      navigasi('/mahasiswa', { state: { pesan: `Mahasiswa ${muatan.nama} berhasil ditambahkan` } })
    } catch (galat) {
      const hasil = normalkanGalat(galat)
      setPesanGalat(hasil.pesan)
      setGalatField(hasil.galatField)
    } finally {
      setSedangMenyimpan(false)
    }
  }

  function pesanField(nama) {
    const pesan = ambilGalatField(galatField, nama)
    return pesan ? <div style={{ color: 'crimson', fontSize: 13 }}>{pesan}</div> : null
  }

  const kotak = { marginBottom: 12 }

  return (
    <Kerangka judul="Tambah Mahasiswa">
      {pesanGalat && <p style={{ color: 'crimson' }}>{pesanGalat}</p>}
      <form onSubmit={tanganiKirim} noValidate>
        <div style={kotak}>
          <label htmlFor="program-studi">Program Studi</label>{' '}
          {programStudiGagal ? (
            <input
              id="program-studi"
              type="number"
              min="1"
              placeholder="ID program studi"
              value={isian.program_studi_id}
              onChange={(e) => ubah('program_studi_id', e.target.value)}
            />
          ) : (
            <select
              id="program-studi"
              value={isian.program_studi_id}
              onChange={(e) => ubah('program_studi_id', e.target.value)}
            >
              <option value="">Pilih program studi</option>
              {programStudi.map((ps) => (
                <option key={ps.id} value={ps.id}>
                  {ps.kode} - {ps.nama}
                </option>
              ))}
            </select>
          )}
          {pesanField('program_studi_id')}
        </div>
        <div style={kotak}>
          <label htmlFor="nim">NIM</label>{' '}
          <input id="nim" value={isian.nim} onChange={(e) => ubah('nim', e.target.value)} />
          {pesanField('nim')}
        </div>
        <div style={kotak}>
          <label htmlFor="nama">Nama</label>{' '}
          <input id="nama" value={isian.nama} onChange={(e) => ubah('nama', e.target.value)} />
          {pesanField('nama')}
        </div>
        <div style={kotak}>
          <label htmlFor="email">Email</label>{' '}
          <input id="email" type="email" value={isian.email} onChange={(e) => ubah('email', e.target.value)} />
          {pesanField('email')}
        </div>
        <div style={kotak}>
          <label htmlFor="angkatan">Angkatan</label>{' '}
          <input id="angkatan" type="number" value={isian.angkatan} onChange={(e) => ubah('angkatan', e.target.value)} />
          {pesanField('angkatan')}
        </div>
        <div style={kotak}>
          <label htmlFor="ipk">IPK</label>{' '}
          <input id="ipk" type="number" step="0.01" value={isian.ipk} onChange={(e) => ubah('ipk', e.target.value)} />
          {pesanField('ipk')}
        </div>
        <div style={kotak}>
          <label>
            <input type="checkbox" checked={isian.aktif} onChange={(e) => ubah('aktif', e.target.checked)} /> Aktif
          </label>
        </div>
        <button type="submit" disabled={sedangMenyimpan}>
          {sedangMenyimpan ? 'Menyimpan' : 'Simpan'}
        </button>{' '}
        <Link to="/mahasiswa">Batal</Link>
      </form>
    </Kerangka>
  )
}
