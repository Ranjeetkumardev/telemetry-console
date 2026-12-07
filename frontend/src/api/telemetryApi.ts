import { apiGet } from './client'
import type { DevicesResponse, ReadingsResponse } from '../types/telemetry'

export const getDevices = (signal: AbortSignal) => apiGet<DevicesResponse>('/api/v1/devices', signal)

export function getReadings(id: string, from: Date, to: Date, signal: AbortSignal) {
  // One hour at the simulator's five-second cadence can contain 721 inclusive samples.
  const query = new URLSearchParams({ from: from.toISOString(), to: to.toISOString(), limit: '1000' })
  return apiGet<ReadingsResponse>('/api/v1/devices/' + encodeURIComponent(id) + '/readings?' + query, signal)
}


// import { apiGet } from './client'
// import type { DevicesResponse, ReadingsResponse } from '../types/telemetry'

// export const getDevices = () => apiGet<DevicesResponse>('/api/v1/devices')
// export const getReadings = (id: string, from: string, to: string, limit = 500) =>
//   apiGet<ReadingsResponse>(`/api/v1/devices/${encodeURIComponent(id)}/readings?from=${encodeURIComponent(from)}&to=${encodeURIComponent(to)}&limit=${limit}`)
