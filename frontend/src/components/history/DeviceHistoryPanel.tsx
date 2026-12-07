import { lazy, Suspense, useMemo } from 'react'
import { ArrowUp, ChartNoAxesCombined, Download, MapPin, Radio } from 'lucide-react'
import { useDashboardStore } from '../../store/dashboardStore'
import { coordinates, elapsed, isReporting, readingValue, utcTime } from '../../lib/telemetry'
import { downloadReadings } from '../../lib/csv'

const Chart = lazy(() => import('./TemperatureChart').then((m) => ({ default: m.TemperatureChart })))

interface Props { now: number; minutes: number; onWindowChange: (minutes: number) => void }

export function DeviceHistoryPanel({ now, minutes, onWindowChange }: Props) {
  const devices = useDashboardStore((s) => s.devices)
  const selectedId = useDashboardStore((s) => s.selectedId)
  const readings = useDashboardStore((s) => s.readings)
  const status = useDashboardStore((s) => s.historyStatus)
  const retry = useDashboardStore((s) => s.sync)
  const device = devices.find((d) => d.device_id === selectedId)
  const from = now - minutes * 60_000
  const points = useMemo(() => readings.filter((r) => {
    const t = Date.parse(r.timestamp)
    return t >= from && t <= now
  }), [readings, from, now])
  const last = device?.latest
  const online = device && isReporting(device, now)

  return (
    <section className="card history" id="history" aria-labelledby="history-title" tabIndex={-1}>
      <aside className="instrument">
        <div className="instrument-label"><Radio size={16}/>Selected sensor</div>
        <h2>{device?.device_id ?? 'Awaiting sensor'}</h2>
        {device && <span className={'instrument-status ' + (online ? 'up' : '')}><i className="status-dot"/>{online ? 'Reporting' : 'Silent'}</span>}
        <div className="instrument-values">
          <div><span>Temperature</span><strong>{readingValue(last?.temperature_c)}<small>°C</small></strong></div>
          <div><span>Humidity</span><strong>{readingValue(last?.humidity_pct)}<small>%</small></strong></div>
        </div>
        <div className="instrument-location"><MapPin size={13}/>{device ? coordinates(device.location.latitude, device.location.longitude) : 'Awaiting location'}</div>
        <div className="instrument-seen">{device ? 'Last seen ' + elapsed(device.last_seen, now) : 'No reading received'}</div>
      </aside>
      <div className="history-chart">
        <header className="chart-heading"><div className="section-title"><ChartNoAxesCombined size={19}/><h2 id="history-title">Temperature history</h2></div>
          <div className="chart-actions"><div className="segmented" role="group" aria-label="History window">
            {[15, 30, 60].map((n) => <button key={n} onClick={() => onWindowChange(n)} aria-pressed={minutes === n}>{n === 60 ? '1h' : n + 'm'}</button>)}
          </div><button className="button download" title="Export readings as CSV" aria-label="Export readings as CSV" disabled={!points.length || !selectedId}
            onClick={() => device && downloadReadings(device, minutes, points)}><Download size={15}/><span>CSV</span></button></div>
        </header>
        <div className="plot-meta"><span><i className="line-key"/>Temperature (°C)</span>
          <span>{points.length.toLocaleString()} {points.length === 1 ? 'sample' : 'samples'} · UTC</span></div>
        {status === 'error' && device && <div className="inline-notice" role="status">History request failed. <button onClick={retry}>Retry</button></div>}
        {points.length ? <Suspense fallback={<div className="plot empty">Loading chart…</div>}>
          <Chart readings={points} from={from} to={now}/>
        </Suspense> : <div className="plot empty">
          <strong>{!device ? 'Select a sensor to view its history' : status === 'loading' ? 'Loading history…' : 'No readings in this window'}</strong>
          {device && status !== 'loading' && <span>{utcTime(from)}–{utcTime(now)} UTC</span>}
        </div>}
      </div>
      <a className="back-map" href="#sensor-map"><ArrowUp size={13}/>Back to map</a>
    </section>
  )
}