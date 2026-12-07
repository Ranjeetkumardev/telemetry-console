import { Component, type ReactNode } from 'react'

export class ErrorBoundary extends Component<{ children: ReactNode }, { failed: boolean }> {
  state = { failed: false }
  static getDerivedStateFromError() { return { failed: true } }
  render() {
    if (this.state.failed) return (
      <main className="fatal" role="alert">
        <h1>Dashboard unavailable</h1>
        <p>Reload to reconnect to the telemetry service.</p>
        <button className="button" onClick={() => window.location.reload()}>Reload dashboard</button>
      </main>
    )
    return this.props.children
  }
}