import { create } from 'zustand'
import { mergeDevices } from '../lib/telemetry'
import { mergeReadings } from '../lib/mergeReadings'
import type { Device, LiveReading, ReadingPoint } from '../types/telemetry'

type LoadState = 'loading' | 'ready' | 'error'
type Connection = 'connecting' | 'live' | 'reconnecting'

interface DashboardState {
  devices: Device[]
  selectedId: string | null
  readings: ReadingPoint[]
  connection: Connection
  fleetStatus: LoadState
  historyStatus: LoadState
  revision: number
  sync: () => void
  setConnection: (connection: Connection) => void
  receiveFleet: (devices: Device[]) => void
  fleetFailed: () => void
  selectDevice: (id: string) => void
  receiveReading: (reading: LiveReading) => void
  receiveHistory: (id: string, readings: ReadingPoint[]) => void
  historyFailed: (id: string) => void
}

export const useDashboardStore = create<DashboardState>((set) => ({
  devices: [], selectedId: null, readings: [], connection: 'connecting',
  fleetStatus: 'loading', historyStatus: 'loading', revision: 0,
  sync: () => set((s) => ({ revision: s.revision + 1 })),
  setConnection: (connection) => set({ connection }),
  receiveFleet: (incoming) => set((s) => {
    const devices = mergeDevices(s.devices, incoming)
    return { devices, selectedId: s.selectedId ?? devices[0]?.device_id ?? null, fleetStatus: 'ready' }
  }),
  fleetFailed: () => set({ fleetStatus: 'error' }),
  selectDevice: (id) => set((s) => id === s.selectedId ? s : {
    selectedId: id, readings: [], historyStatus: 'loading',
  }),
  receiveReading: (reading) => set((s) => {
    const { device_id, location, timestamp, temperature_c, humidity_pct } = reading
    const point = { timestamp, temperature_c, humidity_pct }
    const selectedId = s.selectedId ?? device_id
    return {
      devices: mergeDevices(s.devices, [{
        device_id, location, first_seen: timestamp, last_seen: timestamp, latest: point,
      }]),
      selectedId,
      readings: selectedId === device_id ? mergeReadings(s.readings, [point]) : s.readings,
    }
  }),
  receiveHistory: (id, history) => set((s) => id === s.selectedId ? {
    readings: mergeReadings(history, s.readings), historyStatus: 'ready',
  } : s),
  historyFailed: (id) => set((s) => id === s.selectedId ? { historyStatus: 'error' } : s),
}))
 