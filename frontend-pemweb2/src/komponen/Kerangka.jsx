import { useNavigate } from 'react-router-dom'
import { logout } from '../api/layananAuth'
import { backend } from '../api/konfigurasi'

// Kerangka halaman terlindungi: judul, penanda backend aktif, dan tombol keluar.
export default function Kerangka({ judul, children }) {
  const navigasi = useNavigate()

  async function tanganiKeluar() {
    try {
      await logout()
    } catch {
      // Token mungkin sudah kedaluwarsa; sesi lokal tetap dibersihkan.
    }
    sessionStorage.removeItem('token')
    navigasi('/login', { replace: true })
  }

  return (
    <div style={{ maxWidth: 900, margin: '40px auto', padding: '0 16px' }}>
      <div style={{ display: 'flex', justifyContent: 'space-between', alignItems: 'center' }}>
        <small>Backend aktif: <strong>{backend.nama}</strong></small>
        <button onClick={tanganiKeluar}>Keluar</button>
      </div>
      <h1>{judul}</h1>
      {children}
    </div>
  )
}
