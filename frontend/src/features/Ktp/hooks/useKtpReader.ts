import { useEffect, useRef, useState } from 'preact/hooks'

const TYPES = ['image/png', 'image/jpeg']
const MAX_BYTES = 5242880
const BAD_TYPE = 'Hanya gambar PNG atau JPEG yang didukung.'

export function useKtpReader() {
  const [preview, setPreview] = useState('')
  const [loading, setLoading] = useState(false)
  const [json, setJson] = useState('')
  const [error, setError] = useState('')
  // refs: the paste listener is registered once and must see the current values
  const busy = useRef(false)
  const previewUrl = useRef('')

  function reject(message: string) {
    setJson('')
    setError(message)
  }

  async function send(file: File) {
    if (busy.current) return
    if (!TYPES.includes(file.type)) return reject(BAD_TYPE)
    if (file.size > MAX_BYTES) return reject('Ukuran file maksimal 5 MB.')

    busy.current = true
    URL.revokeObjectURL(previewUrl.current)
    previewUrl.current = URL.createObjectURL(file)
    setPreview(previewUrl.current)
    setLoading(true)
    setJson('')
    setError('')

    const form = new FormData()
    form.append('image', file)
    try {
      const res = await fetch('/api/v1/ktp', { method: 'POST', body: form })
      const body = await res.json()
      if (res.ok) setJson(JSON.stringify(body, null, 2))
      else setError(body.error.message)
    } catch {
      setError('Gagal menghubungi server')
    }
    busy.current = false
    setLoading(false)
  }

  useEffect(() => {
    function onPaste(e: ClipboardEvent) {
      if (busy.current) return
      const items = Array.from(e.clipboardData?.items ?? [])
      const file = items.find((i) => TYPES.includes(i.type))?.getAsFile()
      if (file) send(file)
      else if (items.some((i) => i.kind === 'file')) reject(BAD_TYPE)
    }
    window.addEventListener('paste', onPaste)
    return () => window.removeEventListener('paste', onPaste)
  }, [])

  return { preview, loading, json, error, send }
}
