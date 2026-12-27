export function JsonResult({ json }: { json: string }) {
  return (
    <>
      <button onClick={() => navigator.clipboard.writeText(json)}>Salin JSON</button>
      <pre>{json}</pre>
    </>
  )
}
