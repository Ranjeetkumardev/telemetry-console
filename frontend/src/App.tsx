import { useEffect, useRef, useState } from 'react'
import { AudioLines, CalendarDays, Clock3 } from 'lucide-react'
import { ErrorBoundary } from './components/common/ErrorBoundary'
import { ConnectionStatus } from './components/common/ConnectionStatus'
import { DeviceMap } from './components/map/DeviceMap'
import { DeviceHistoryPanel } from './components/history/DeviceHistoryPanel'
import { DeviceDirectory } from './components/fleet/DeviceDirectory'
import { FleetSummary } from './components/fleet/FleetSummary'
import { useTelemetryStream } from './hooks/useTelemetryStream'
import { useDeviceHistory } from './hooks/useDeviceHistory'
import { useDashboardStore } from './store/dashboardStore'
import { utcTime } from './lib/telemetry'

const utcDate = new Intl.DateTimeFormat('en-GB', { timeZone: 'UTC', day: '2-digit', month: 'short', year: 'numeric' })

function Dashboard() {
  useTelemetryStream()
  useDeviceHistory()
  const devices = useDashboardStore((s) => s.devices)
  const fleetStatus = useDashboardStore((s) => s.fleetStatus)
  const [now, setNow] = useState(Date.now)
  const [minutes, setMinutes] = useState(60)
  const panel = useRef<HTMLDivElement>(null)

  useEffect(() => {
    const timer = window.setInterval(() => setNow(Date.now()), 1000)
    return () => window.clearInterval(timer)
  }, [])

  function inspect(id: string) {
    useDashboardStore.getState().selectDevice(id)
    setMinutes(60)
    requestAnimationFrame(() => {
      const history = panel.current?.querySelector('section')
      history?.focus({ preventScroll: true })
      history?.scrollIntoView({ block: 'nearest', behavior: window.matchMedia('(prefers-reduced-motion: reduce)').matches ? 'instant' : 'smooth' })
    })
  }

  return (
    <>
      <a href="#overview" className="skip-link">Skip to dashboard</a>
      <header className="topbar">
        <div className="shell top-inner">
          <div className="brand">
            <span className="brand-mark">
              <AudioLines size={21} strokeWidth={2.5}/>
            </span>
            Fieldwork
          </div>
          <span className="product">Telemetry console</span>
          <div className="top-values">
            <ConnectionStatus/>
            <span className="clock">
              <Clock3 size={14}/>
              {utcTime(now, true)} <small>UTC</small>
            </span>
          </div>
        </div>
      </header>

      <main id="overview" className="shell workspace">
        <div className="overview-heading">
          <h1>Fleet overview</h1>
          <span className="today">
            <CalendarDays size={15}/>
            {utcDate.format(now)}
          </span>
        </div>

        {fleetStatus === 'error' && (
          <div className="inline-notice" role="status">
            Unable to refresh the sensor list.
            <button onClick={useDashboardStore.getState().sync}>Retry</button>
          </div>
        )}

        <FleetSummary devices={devices} now={now} known={fleetStatus === 'ready' || devices.length > 0}/>

        <div className="fleet-grid">
          <DeviceMap now={now} onSelect={inspect}/>
          <DeviceDirectory now={now} onSelect={inspect}/>
        </div>

        <div ref={panel}>
          <DeviceHistoryPanel now={now} minutes={minutes} onWindowChange={setMinutes}/>
        </div>
      </main>
    </>
  )
}

export default function App() {
  return <ErrorBoundary><Dashboard/></ErrorBoundary>
}

