import { useEffect, useState } from 'react'

// Mengembalikan nilai yang baru berubah setelah `jeda` milidetik tanpa perubahan
// (debounce), sehingga pencarian tidak mengirim permintaan di setiap ketukan.
export default function useTunda(nilai, jeda) {
  const [nilaiTunda, setNilaiTunda] = useState(nilai)

  useEffect(() => {
    const penunda = setTimeout(() => setNilaiTunda(nilai), jeda)
    return () => clearTimeout(penunda)
  }, [nilai, jeda])

  return nilaiTunda
}
