import { HOUR_MS } from '../config'
import type { ReadingPoint } from '../types/telemetry'

// REST backfill can arrive after a socket update. Both describe the same samples.
export function mergeReadings(existing: ReadingPoint[], incoming: ReadingPoint[], now = Date.now()) {
  const byTime = new Map<number, ReadingPoint>()
  for (const reading of [...existing, ...incoming]) {
    const time = Date.parse(reading.timestamp)
    if (time >= now - HOUR_MS) byTime.set(time, reading)
  }
  return [...byTime.entries()].sort(([a], [b]) => a - b).map(([, point]) => point)
}
 