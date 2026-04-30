import type { AggregationPoint, Severity } from '../types/api'

const palette: Record<Severity, string> = {
  P0: '#e11d48',
  P1: '#f97316',
  P2: '#f59e0b',
  P3: '#14b8a6',
}

export function TimeseriesChart({ points }: { points: AggregationPoint[] }) {
  const buckets = Array.from(
    points.reduce((map, point) => {
      const current = map.get(point.bucketStart) ?? {
        P0: 0,
        P1: 0,
        P2: 0,
        P3: 0,
      }
      current[point.severity] += point.signalCount
      map.set(point.bucketStart, current)
      return map
    }, new Map<string, Record<Severity, number>>()),
  )

  if (buckets.length === 0) {
    return (
      <div className="flex h-48 items-center justify-center rounded-3xl border border-dashed border-slate-300 bg-slate-50 text-sm text-slate-500">
        Aggregations will appear after signals start flowing through the
        pipeline.
      </div>
    )
  }

  const width = 720
  const height = 220
  const padding = 24
  const maxValue = Math.max(
    ...buckets.map(
      ([, totals]) => totals.P0 + totals.P1 + totals.P2 + totals.P3,
    ),
    1,
  )

  const buildPolyline = (severity: Severity) =>
    buckets
      .map(([, totals], index) => {
        const x =
          padding +
          (index * (width - padding * 2)) / Math.max(buckets.length - 1, 1)
        const y =
          height -
          padding -
          (totals[severity] * (height - padding * 2)) / maxValue

        return `${x},${y}`
      })
      .join(' ')

  return (
    <div className="rounded-3xl border border-white/70 bg-white/85 p-5 shadow-[0_24px_60px_-36px_rgba(15,23,37,0.42)]">
      <div className="mb-4 flex items-center justify-between gap-3">
        <div>
          <p className="text-sm font-semibold text-slate-900">
            Signal aggregation
          </p>
          <p className="text-sm text-slate-500">
            Per-minute volume by severity.
          </p>
        </div>
        <div className="flex flex-wrap gap-2 text-xs text-slate-500">
          {Object.entries(palette).map(([severity, color]) => (
            <span key={severity} className="inline-flex items-center gap-2">
              <span
                className="h-2.5 w-2.5 rounded-full"
                style={{ backgroundColor: color }}
              />
              {severity}
            </span>
          ))}
        </div>
      </div>

      <svg viewBox={`0 0 ${width} ${height}`} className="h-56 w-full">
        <defs>
          <linearGradient id="baseline" x1="0" x2="0" y1="0" y2="1">
            <stop offset="0%" stopColor="#dbe4f0" stopOpacity="0.35" />
            <stop offset="100%" stopColor="#dbe4f0" stopOpacity="0.05" />
          </linearGradient>
        </defs>

        <rect
          x={padding}
          y={padding}
          width={width - padding * 2}
          height={height - padding * 2}
          fill="url(#baseline)"
          rx="18"
        />

        {[0.25, 0.5, 0.75].map((ratio) => (
          <line
            key={ratio}
            x1={padding}
            x2={width - padding}
            y1={height - padding - (height - padding * 2) * ratio}
            y2={height - padding - (height - padding * 2) * ratio}
            stroke="#d9e0ea"
            strokeDasharray="4 6"
          />
        ))}

        {(Object.keys(palette) as Severity[]).map((severity) => (
          <polyline
            key={severity}
            fill="none"
            points={buildPolyline(severity)}
            stroke={palette[severity]}
            strokeLinecap="round"
            strokeLinejoin="round"
            strokeWidth="3"
          />
        ))}
      </svg>
    </div>
  )
}
