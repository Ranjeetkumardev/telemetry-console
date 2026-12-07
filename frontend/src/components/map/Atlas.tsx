import { useMemo } from 'react'
import { useMap } from 'react-leaflet'

type Label = [string, number, number, 'country' | 'city' | 'water', number]
const labels: Label[] = [
  ['South Asia', 22, 78, 'country', 3],
  ['India', 21, 78, 'country', 4],
  ['China', 35, 104, 'country', 4],
  ['Australia', -25, 134, 'country', 4],
  ['Indian Ocean', -10, 78, 'water', 3],
  ['Delhi', 28.6139, 77.209, 'city', 5],
  ['Mumbai', 19.076, 72.8777, 'city', 5],
]

export function AtlasImagery() {
  return <div className="atlas-fallback" aria-hidden="true" />
}

export function AtlasLabels({ view }: { view: number }) {
  const map = useMap()
  const placed = useMemo(() => {
    const bounds = map.getBounds(), zoom = map.getZoom(), size = map.getSize()
    const accepted: { name: string; kind: string; x: number; y: number; w: number }[] = []
    for (const [name, lat, lng, kind, minZoom] of [...labels].sort((a, b) => a[4] - b[4])) {
      if (minZoom > zoom || !bounds.contains([lat, lng])) continue
      const p = map.latLngToContainerPoint([lat, lng])
      const w = name.length * (kind === 'country' ? 8 : 6)
      if (p.x < 8 || p.y < 8 || p.x > size.x - 8 || p.y > size.y - 8) continue
      if (accepted.some((a) => Math.abs(a.x - p.x) < (a.w + w) / 2 + 8 && Math.abs(a.y - p.y) < 18)) continue
      accepted.push({ name, kind, x: p.x, y: p.y, w })
    }
    return accepted
  }, [map, view])
  return <div className="atlas-labels" aria-hidden="true">
    {placed.map((p) => <span key={p.name + p.kind} className={'place ' + p.kind} style={{ left: p.x, top: p.y }}>{p.name}</span>)}
  </div>
}