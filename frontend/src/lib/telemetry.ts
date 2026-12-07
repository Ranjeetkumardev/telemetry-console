import { SILENT_AFTER_MS } from '../config'
import type { Device, LiveReading, ReadingPoint } from '../types/telemetry'

export function isReporting(device: Device, now: number) {
  return now - Date.parse(device.last_seen) <= SILENT_AFTER_MS
}

export function validReading(value: unknown): value is LiveReading {
  if (typeof value !== 'object' || value === null) return false
  const point = value as Partial<LiveReading>
  const latitude = point.location?.latitude
  const longitude = point.location?.longitude

  return typeof point.device_id === 'string' && point.device_id.length > 0
    && typeof point.timestamp === 'string' && Number.isFinite(Date.parse(point.timestamp))
    && Number.isFinite(point.temperature_c)
    && Number.isFinite(point.humidity_pct)
    && typeof latitude === 'number' && Math.abs(latitude) <= 90
    && typeof longitude === 'number' && Math.abs(longitude) <= 180
}

export function mergeDevices(previous: Device[], incoming: Device[]) {
  const byId = new Map(previous.map((device) => [device.device_id, device]))

  for (const device of incoming) {
    const old = byId.get(device.device_id)
    if (!old) {
      byId.set(device.device_id, device)
      continue
    }

    const newest = Date.parse(device.last_seen) >= Date.parse(old.last_seen) ? device : old
    const previousTime = old.latest ? Date.parse(old.latest.timestamp) : -Infinity
    const latest = device.latest && Date.parse(device.latest.timestamp) >= previousTime
      ? device.latest
      : old.latest

    byId.set(device.device_id, {
      ...newest,
      latest,
      first_seen: Date.parse(old.first_seen) < Date.parse(device.first_seen)
        ? old.first_seen
        : device.first_seen,
    })
  }

  return [...byId.values()].sort((a, b) => a.device_id.localeCompare(b.device_id))
}

export function elapsed(iso: string, now: number) {
  const seconds = Math.max(0, Math.floor((now - Date.parse(iso)) / 1000))
  if (seconds < 2) return 'just now'
  if (seconds < 60) return `${seconds}s ago`
  if (seconds < 3600) return `${Math.floor(seconds / 60)}m ago`
  if (seconds < 86400) return `${Math.floor(seconds / 3600)}h ago`
  return `${Math.floor(seconds / 86400)}d ago`
}

export const readingValue = (value: number | undefined) =>
  value === undefined ? '—' : value.toFixed(1)

export const utcTime = (time: number | string, seconds = false) =>
  new Date(time).toISOString().slice(11, seconds ? 19 : 16)

export function coordinates(lat: number, lon: number) {
  return `${Math.abs(lat).toFixed(2)}°${lat < 0 ? 'S' : 'N'}  ${Math.abs(lon).toFixed(2)}°${lon < 0 ? 'W' : 'E'}`
}
