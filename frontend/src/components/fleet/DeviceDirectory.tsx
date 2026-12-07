import { useState } from 'react'
import { ChevronRight, ListFilter, Radio, Search, X } from 'lucide-react'
import { elapsed, isReporting, readingValue } from '../../lib/telemetry'
import { useDashboardStore } from '../../store/dashboardStore'

interface Props { now: number; onSelect: (id: string) => void }

export function DeviceDirectory({ now, onSelect }: Props) {
  const [query, setQuery] = useState('')
  const [filter, setFilter] = useState('all')
  const devices = useDashboardStore((s) => s.devices)
  const selected = useDashboardStore((s) => s.selectedId)
  const loadState = useDashboardStore((s) => s.fleetStatus)
  const shown = devices.filter((d) => d.device_id.toLowerCase().includes(query.trim().toLowerCase())
    && (filter === 'all' || isReporting(d, now) === (filter === 'reporting')))
  const filtering = Boolean(query || filter !== 'all')
  return (
    <section className="card directory" aria-labelledby="directory-title">
      <header className="card-heading"><div className="section-title"><Radio size={19} /><h2 id="directory-title">Sensor directory</h2></div>
        <span className="count">{devices.length}</span>
      </header>
      <div className="directory-tools">
        <div className="search"><Search size={15} /><input aria-label="Search sensors" placeholder="Find a sensor…" value={query} onChange={(e) => setQuery(e.target.value)} />
          {query && <button className="bare" aria-label="Clear search" onClick={() => setQuery('')}><X size={13} /></button>}
        </div>
        <label className="filter"><ListFilter size={15} /><select aria-label="Filter sensors by status" value={filter} onChange={(e) => setFilter(e.target.value)}>
          <option value="all">All statuses</option><option value="reporting">Reporting</option><option value="silent">Silent</option>
        </select></label>
      </div>
      <ul className="directory-list">
        {shown.map((device) => {
          const online = isReporting(device, now)
          return <li key={device.device_id}>
            <button type="button" className={'sensor-row' + (device.device_id === selected ? ' selected' : '')}
              aria-pressed={device.device_id === selected} onClick={() => onSelect(device.device_id)}>
              <span className={'sensor-icon ' + (online ? 'reporting' : 'silent')}><Radio size={17}/></span>
              <span className="sensor-name"><strong>{device.device_id}</strong><small>
                <i className={'dot ' + (online ? 'green-dot' : '')} />{online ? 'Reporting' : 'Silent'} · {elapsed(device.last_seen, now)}
              </small></span>
              <span className="row-reading">{readingValue(device.latest?.temperature_c)}<small> °C</small></span>
              <ChevronRight size={14} className="row-arrow"/>
            </button>
          </li>
        })}
      </ul>
      {!shown.length && <div className="empty directory-empty">
        <strong>{filtering ? 'No matching sensors' : loadState === 'loading' ? 'Loading sensors…' :
          loadState === 'error' ? 'Sensor list unavailable' : 'Waiting for the first sensor'}</strong>
        {filtering && <button className="text-button" onClick={() => { setQuery(''); setFilter('all') }}>Clear filters</button>}
        {!filtering && loadState === 'ready' && <span>Start the simulator to see its first reading.</span>}
      </div>}
    </section>
  )
}