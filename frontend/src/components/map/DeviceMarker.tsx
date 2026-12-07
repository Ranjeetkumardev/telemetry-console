import { Droplet, Thermometer } from 'lucide-react'
import type { Point } from 'leaflet'
import { CHIP_HEIGHT, CHIP_WIDTH, type Position } from './labelLayout'
import type { Device } from '../../types/telemetry'
import { readingValue } from '../../lib/telemetry'

export function DeviceMarker({ device, point, label, selected, online, onSelect }: {
  device: Device; point: Point; label: Position; selected: boolean; online: boolean; onSelect: (id: string) => void
}) {
  const x = Math.max(label.x + 4, Math.min(point.x, label.x + CHIP_WIDTH - 4))
  const y = Math.max(label.y + 3, Math.min(point.y, label.y + CHIP_HEIGHT - 3))
  const kind = (selected ? ' selected' : '') + (online ? '' : ' silent')
  const activate = () => onSelect(device.device_id)
  return <>
    <svg className={'leader' + kind} aria-hidden="true"><line x1={point.x} y1={point.y} x2={x} y2={y}/></svg>
    <button className={'map-fix' + kind} style={{ left: point.x, top: point.y }}
      title={device.device_id} aria-label={'Open history for ' + device.device_id} tabIndex={-1} onClick={activate}/>
    <button type="button" className={'map-chip' + kind} aria-label={'Inspect ' + device.device_id} aria-pressed={selected}
      style={{ left: label.x, top: label.y, width: CHIP_WIDTH, height: CHIP_HEIGHT }} onClick={activate}>
      <strong>{device.device_id}</strong>
      <span className="chip-values"><span><Thermometer/>{readingValue(device.latest?.temperature_c)}°C</span>
        <span><Droplet/>{readingValue(device.latest?.humidity_pct)}%</span></span>
    </button>
  </>
}