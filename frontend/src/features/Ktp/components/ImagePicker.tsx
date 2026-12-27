type Props = { disabled: boolean; onPick: (file: File) => void }

export function ImagePicker({ disabled, onPick }: Props) {
  return (
    <input
      type="file"
      accept="image/png,image/jpeg"
      aria-label="Pilih gambar KTP"
      disabled={disabled}
      onChange={(e) => {
        const file = e.currentTarget.files?.[0]
        e.currentTarget.value = '' // so the same file can be chosen again
        if (file) onPick(file)
      }}
    />
  )
}
