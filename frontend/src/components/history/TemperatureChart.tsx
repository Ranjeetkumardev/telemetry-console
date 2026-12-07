import { useId, useMemo } from 'react'
import { Area, AreaChart, CartesianGrid, ResponsiveContainer, Tooltip, XAxis, YAxis } from 'recharts'
import type { ReadingPoint } from '../../types/telemetry'
import { utcTime } from '../../lib/telemetry'
import { SILENT_AFTER_MS } from '../../config'

export function TemperatureChart({ readings, from, to }: { readings: ReadingPoint[]; from: number; to: number }) {
  const gradient = useId().replace(/:/g, '')
  const data = useMemo(() => {
    const result: { at: number; temperature: number | null }[] = []
    let last = 0
    for (const point of readings) {
      const at = Date.parse(point.timestamp)
      // Break the line across telemetry outages instead of drawing an invented trend.
      if (last && at - last > SILENT_AFTER_MS) result.push({ at: (last + at) / 2, temperature: null })
      result.push({ at, temperature: point.temperature_c })
      last = at
    }
    return result
  }, [readings])
  const ticks = Array.from({ length: 5 }, (_, i) => Math.round(from + (to - from) * i / 4))
  return (
    <div className="plot">
      <ResponsiveContainer width="100%" height="100%" minWidth={0}>
        <AreaChart data={data} margin={{ top: 12, right: 16, left: 0, bottom: 0 }} accessibilityLayer>
          <defs><linearGradient id={gradient} x1="0" y1="0" x2="0" y2="1">
            <stop offset="0%" stopColor="#db7246" stopOpacity={0.25}/><stop offset="100%" stopColor="#db7246" stopOpacity={0.015}/>
          </linearGradient></defs>
          <CartesianGrid vertical={false} stroke="#e0e4df" strokeDasharray="3 5"/>
          <XAxis dataKey="at" type="number" domain={[from, to]} ticks={ticks} allowDataOverflow
            tickFormatter={(n) => utcTime(n)} tickMargin={8} tickLine={false} axisLine={false} minTickGap={20} height={27}/>
          <YAxis dataKey="temperature" width={40} domain={[(n: number) => Math.floor(n - 0.5), (n: number) => Math.ceil(n + 0.5)]}
            tickFormatter={(n: number) => n + '°'} tickCount={5} tickLine={false} axisLine={false}/>
          <Tooltip isAnimationActive={false} labelFormatter={(v) => utcTime(Number(v), true) + ' UTC'}
            formatter={(v) => [Number(v).toFixed(1) + ' °C', 'Temperature']} cursor={{ stroke: '#aeaea4', strokeDasharray: '3 3' }}/>
          <Area type="linear" dataKey="temperature" stroke="#bb4e2b" strokeWidth={2} fill={'url(#' + gradient + ')'}
            dot={readings.length === 1 ? { r: 3, fill: '#bb4e2b' } : false} activeDot={{ r: 4 }} connectNulls={false} isAnimationActive={false}/>
        </AreaChart>
      </ResponsiveContainer>
    </div>
  )
}