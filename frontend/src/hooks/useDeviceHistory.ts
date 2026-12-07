import { useEffect } from 'react'
import { getDevices, getReadings } from '../api/telemetryApi'
import { HOUR_MS } from '../config'
import { useDashboardStore } from '../store/dashboardStore'

export function useDeviceHistory() {
  const revision = useDashboardStore((s) => s.revision)
  const selectedId = useDashboardStore((s) => s.selectedId)

  useEffect(() => {
    const request = new AbortController()
    const store = useDashboardStore.getState()
    getDevices(request.signal)
      .then(({ devices }) => { if (!request.signal.aborted) store.receiveFleet(devices) })
      .catch(() => { if (!request.signal.aborted) store.fleetFailed() })
    return () => request.abort()
  }, [revision])

  useEffect(() => {
    if (!selectedId) return
    const request = new AbortController()
    const store = useDashboardStore.getState()
    const now = new Date()
    getReadings(selectedId, new Date(now.getTime() - HOUR_MS), now, request.signal)
      .then(({ device_id, readings }) => {
        if (!request.signal.aborted && device_id === selectedId) store.receiveHistory(device_id, readings)
      })
      .catch(() => { if (!request.signal.aborted) store.historyFailed(selectedId) })
    return () => request.abort()
  }, [selectedId, revision])
}
 