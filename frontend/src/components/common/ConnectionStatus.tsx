import { useDashboardStore } from '../../store/dashboardStore'

export function ConnectionStatus() {
  const status = useDashboardStore((s) => s.connection)
  const label = { live: 'Stream connected', connecting: 'Connecting', reconnecting: 'Reconnecting' }[status]
  return <span className={'connection ' + status} role="status"><i className="status-dot" />{label}</span>
}