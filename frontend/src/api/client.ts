export async function apiGet<T>(path: string, signal: AbortSignal): Promise<T> {
  const response = await fetch(path, {
    signal: AbortSignal.any([signal, AbortSignal.timeout(12_000)]),
    headers: { Accept: 'application/json' },
    cache: 'no-store',
  })
  if (!response.ok) throw new Error('Request failed (' + response.status + ')')
  return response.json() as Promise<T>
}


// export async function apiGet<T>(path: string): Promise<T> {
//   const response = await fetch(path)
//   if (!response.ok) throw new Error(`Request failed (${response.status})`)
//   return response.json() as Promise<T>
// }
