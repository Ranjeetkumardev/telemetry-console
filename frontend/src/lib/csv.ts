import type { Device, ReadingPoint } from '../types/telemetry'

const csv = (value: string | number) => `"${String(value).replace(/"/g, '""')}"`

export function readingsCSV(device: Device, points: ReadingPoint[]) {
  const header = ['sensor_id', 'latitude', 'longitude', 'first_seen_utc', 'last_seen_utc', 'timestamp_utc', 'temperature_c', 'humidity_pct']
  const rows = points.map((point) => [
    device.device_id,
    device.location.latitude,
    device.location.longitude,
    device.first_seen,
    device.last_seen,
    point.timestamp,
    point.temperature_c,
    point.humidity_pct,
  ])
  return [header.join(','), ...rows.map((row) => row.map(csv).join(','))].join('\r\n') + '\r\n'
}

export function downloadReadings(device: Device, minutes: number, points: ReadingPoint[]) {
  const url = URL.createObjectURL(new Blob(['\uFEFF' + readingsCSV(device, points)], { type: 'text/csv;charset=utf-8' }))
  const link = document.createElement('a')
  link.href = url
  link.download = device.device_id.replace(/[^a-z0-9_-]/gi, '_') + '-' + minutes + 'm-' + new Date().toISOString().slice(0, 10) + '.csv'
  link.click()
  window.setTimeout(() => URL.revokeObjectURL(url), 1000)
}