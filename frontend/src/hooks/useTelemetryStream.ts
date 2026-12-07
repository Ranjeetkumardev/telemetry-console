import { useEffect } from 'react'
import { WS_PATH } from '../config'
import { validReading } from '../lib/telemetry'
import { useDashboardStore } from '../store/dashboardStore'

export function useTelemetryStream() {
  useEffect(() => {
    const store = useDashboardStore.getState()
    let stopped = false
    let socket: WebSocket
    let retry: number
    let delay = 1000

    function connect() {
      const url = new URL(WS_PATH, window.location.href)
      url.protocol = url.protocol === 'https:' ? 'wss:' : 'ws:'
      socket = new WebSocket(url)
      socket.onopen = () => {
        if (stopped) return
        delay = 1000
        store.setConnection('live')
        // The stream has no replay cursor. REST fills the gap across disconnected sessions.
        store.sync()
      }
      socket.onmessage = ({ data }) => {
        if (stopped || typeof data !== 'string') return
        try {
          const event = JSON.parse(data)
          if (event?.type === 'reading' && validReading(event.data)) store.receiveReading(event.data)
        } catch { /* Ignore malformed frames; the next sample is independent. */ }
      }
      socket.onclose = () => {
        if (stopped) return
        store.setConnection('reconnecting')
        retry = window.setTimeout(connect, delay)
        delay = Math.min(delay * 2, 15_000)
      }
    }

    connect()
    // If the stream is down, keep the last-known inventory and chart useful via REST.
    const poll = window.setInterval(() => {
      const { connection, fleetStatus, historyStatus } = useDashboardStore.getState()
      if (connection !== 'live' || fleetStatus === 'error' || historyStatus === 'error') store.sync()
    }, 15_000)

    return () => {
      stopped = true
      window.clearTimeout(retry)
      window.clearInterval(poll)
      socket.onclose = null
      socket.close()
    }
  }, [])
} 