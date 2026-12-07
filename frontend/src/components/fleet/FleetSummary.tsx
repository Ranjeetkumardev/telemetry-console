import { Activity, Boxes, Droplets, Thermometer, type LucideIcon } from 'lucide-react'
import { isReporting, readingValue } from '../../lib/telemetry'
import type { Device } from '../../types/telemetry'

function Metric({ title, value, unit, detail, icon: Icon, tone }: {
  title: string; value: string; unit?: string; detail: string; icon: LucideIcon; tone: string
}) {
  return (
    <article className={'metric ' + tone}>
      <div className="metric-heading"><span className="metric-icon"><Icon size={16} /></span><h2>{title}</h2></div>
      <div className="metric-value">{value}<small>{unit}</small></div>
      <div className="metric-detail">{detail}</div>
    </article>
  )
}

function summarize(values: number[], unit: string) {
  if (!values.length) return { value: '—', detail: 'Awaiting current readings' }
  const mean = values.reduce((sum, v) => sum + v, 0) / values.length
  return {
    value: readingValue(mean),
    detail: readingValue(Math.min(...values)) + '–' + readingValue(Math.max(...values)) + unit + ' across reporting sensors',
  }
}

export function FleetSummary({ devices, now, known }: { devices: Device[]; now: number; known: boolean }) {
  const online = devices.filter((device) => isReporting(device, now))
  const points = online.flatMap((device) => device.latest ? [device.latest] : [])
  const temp = summarize(points.map((p) => p.temperature_c), ' °C')
  const humid = summarize(points.map((p) => p.humidity_pct), '%')
  return (
    <section aria-label="Fleet metrics" className="metrics">
      <Metric title="Registered sensors" value={known ? String(devices.length) : '—'} icon={Boxes} tone="ink"
        detail={known ? (devices.length === 1 ? '1 mapped location' : devices.length + ' mapped locations') : 'Awaiting inventory'} />
      <Metric title="Reporting now" value={known ? String(online.length) : '—'} icon={Activity} tone="green"
        detail={known ? devices.length - online.length + ' silent · 15s threshold' : '15s activity threshold'} />
      <Metric title="Average temperature" unit="°C" icon={Thermometer} tone="orange" {...temp} />
      <Metric title="Average humidity" unit="%" icon={Droplets} tone="blue" {...humid} />
    </section>
  )
}