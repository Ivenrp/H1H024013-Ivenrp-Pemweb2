import { useState } from 'react'
import { useNavigate } from 'react-router-dom'
import { login } from '../api/layananAuth'
import { backend } from '../api/konfigurasi'
import { normalkanGalat } from '../api/galat'

export default function Login() {
  const [email, setEmail] = useState('')
  const [kataSandi, setKataSandi] = useState('')
  const [pesanGalat, setPesanGalat] = useState('')
  const [sedangMemuat, setSedangMemuat] = useState(false)
  const navigasi = useNavigate()

  async function tanganiKirim(peristiwa) {
    peristiwa.preventDefault()
    setPesanGalat('')
    setSedangMemuat(true)

    try {
      const hasil = await login(email, kataSandi)
      const token = backend.ambilToken(hasil)

      if (!token) {
        setPesanGalat('Respons login tidak berisi token')
        return
      }

      sessionStorage.setItem('token', token)
      navigasi('/mahasiswa')
    } catch (galat) {
      setPesanGalat(normalkanGalat(galat).pesan)
    } finally {
      setSedangMemuat(false)
    }
  }

  return (
    <div style={{ maxWidth: 360, margin: '80px auto' }}>
      <small>Backend aktif: <strong>{backend.nama}</strong></small>
      <h1>Masuk</h1>
      {pesanGalat && <p style={{ color: 'crimson' }}>{pesanGalat}</p>}
      <form onSubmit={tanganiKirim}>
        <div>
          <label htmlFor="email">Email</label>
          <input
            id="email"
            type="email"
            value={email}
            onChange={(peristiwa) => setEmail(peristiwa.target.value)}
            required
          />
        </div>
        <div>
          <label htmlFor="kata-sandi">Kata Sandi</label>
          <input
            id="kata-sandi"
            type="password"
            value={kataSandi}
            onChange={(peristiwa) => setKataSandi(peristiwa.target.value)}
            required
          />
        </div>
        <button type="submit" disabled={sedangMemuat}>
          {sedangMemuat ? 'Memproses' : 'Masuk'}
        </button>
      </form>
    </div>
  )
}
