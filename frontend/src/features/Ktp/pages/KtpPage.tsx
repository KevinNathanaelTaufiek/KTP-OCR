import { ImagePicker } from '../components/ImagePicker'
import { JsonResult } from '../components/JsonResult'
import { useKtpReader } from '../hooks/useKtpReader'

export function KtpPage() {
  const { preview, loading, json, error, send } = useKtpReader()

  return (
    <main>
      <h1>KTP OCR</h1>
      <p>Tempel gambar KTP dengan Ctrl+V, atau pilih file (PNG/JPEG, maksimal 5 MB).</p>
      <ImagePicker disabled={loading} onPick={send} />
      {preview && <img src={preview} alt="Pratinjau KTP" />}
      {loading && <p role="status">Membaca KTP...</p>}
      {error && <p role="alert">{error}</p>}
      {json && <JsonResult json={json} />}
    </main>
  )
}
