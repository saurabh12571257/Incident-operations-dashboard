import clsx from 'clsx'
import { RefreshCcw, Search } from 'lucide-react'

import { SeverityPill } from '../../components/SeverityPill'
import { StatusBadge } from '../../components/StatusBadge'
import { formatRelative, formatTimestamp } from '../../lib/format'
import type { Severity, WorkItem } from '../../types/api'

const severities: Array<Severity | 'ALL'> = ['ALL', 'P0', 'P1', 'P2', 'P3']

export function IncidentFeed({
  incidents,
  selectedId,
  search,
  severityFilter,
  isRefreshing,
  onSelect,
  onSearchChange,
  onSeverityChange,
}: {
  incidents: WorkItem[]
  selectedId?: string
  search: string
  severityFilter: Severity | 'ALL'
  isRefreshing: boolean
  onSelect: (incidentId: string) => void
  onSearchChange: (value: string) => void
  onSeverityChange: (value: Severity | 'ALL') => void
}) {
  return (
    <section className="rounded-[2rem] border border-white/70 bg-white/85 p-5 shadow-[0_24px_60px_-36px_rgba(15,23,37,0.42)] backdrop-blur">
      <div className="flex items-start justify-between gap-4">
        <div>
          <p className="text-sm font-semibold text-slate-900">
            Active incidents
          </p>
          <p className="text-sm text-slate-500">
            Sorted by severity, then most recent signal.
          </p>
        </div>
        <div className="inline-flex items-center gap-2 rounded-full bg-slate-100 px-3 py-1 text-xs font-medium text-slate-500">
          <RefreshCcw
            className={clsx('h-3.5 w-3.5', isRefreshing && 'animate-spin')}
          />
          Live refresh
        </div>
      </div>

      <div className="mt-5 space-y-3">
        <label className="flex items-center gap-3 rounded-2xl border border-slate-200 bg-slate-50 px-4 py-3 text-slate-500">
          <Search className="h-4 w-4" />
          <input
            value={search}
            onChange={(event) => onSearchChange(event.target.value)}
            placeholder="Search component, title, or summary"
            className="w-full border-none bg-transparent text-sm text-slate-900 outline-none placeholder:text-slate-400"
          />
        </label>

        <div className="flex flex-wrap gap-2">
          {severities.map((value) => (
            <button
              key={value}
              type="button"
              onClick={() => onSeverityChange(value)}
              className={clsx(
                'rounded-full px-3 py-2 text-xs font-semibold tracking-[0.14em] uppercase transition',
                severityFilter === value
                  ? 'bg-slate-900 text-white'
                  : 'bg-slate-100 text-slate-500 hover:bg-slate-200',
              )}
            >
              {value}
            </button>
          ))}
        </div>
      </div>

      <div className="mt-5 space-y-3">
        {incidents.length === 0 ? (
          <div className="rounded-3xl border border-dashed border-slate-300 bg-slate-50 px-5 py-12 text-center text-sm text-slate-500">
            No active incidents match the current filter.
          </div>
        ) : (
          incidents.map((incident) => (
            <button
              key={incident.id}
              type="button"
              onClick={() => onSelect(incident.id)}
              className={clsx(
                'w-full rounded-[1.6rem] border p-4 text-left transition',
                selectedId === incident.id
                  ? 'border-slate-900 bg-slate-900 text-white shadow-[0_30px_50px_-35px_rgba(15,23,37,0.8)]'
                  : 'border-slate-200 bg-slate-50/90 hover:border-slate-300 hover:bg-white',
              )}
            >
              <div className="flex flex-wrap items-center justify-between gap-3">
                <div className="flex items-center gap-2">
                  <SeverityPill severity={incident.severity} />
                  <StatusBadge status={incident.status} />
                </div>
                <p
                  className={clsx(
                    'text-xs font-medium',
                    selectedId === incident.id
                      ? 'text-slate-200'
                      : 'text-slate-500',
                  )}
                >
                  {formatRelative(incident.lastSignalAt)}
                </p>
              </div>

              <div className="mt-4">
                <p className="font-['Space_Grotesk'] text-lg font-semibold">
                  {incident.title}
                </p>
                <p
                  className={clsx(
                    'mt-2 text-sm',
                    selectedId === incident.id
                      ? 'text-slate-300'
                      : 'text-slate-600',
                  )}
                >
                  {incident.summary}
                </p>
              </div>

              <div className="mt-4 flex flex-wrap items-center gap-3 text-xs">
                <span
                  className={clsx(
                    'rounded-full px-3 py-1',
                    selectedId === incident.id
                      ? 'bg-white/10 text-slate-100'
                      : 'bg-white text-slate-500',
                  )}
                >
                  {incident.componentId}
                </span>
                <span
                  className={clsx(
                    'rounded-full px-3 py-1',
                    selectedId === incident.id
                      ? 'bg-white/10 text-slate-100'
                      : 'bg-white text-slate-500',
                  )}
                >
                  {incident.signalCount} signals
                </span>
                <span
                  className={clsx(
                    'rounded-full px-3 py-1',
                    selectedId === incident.id
                      ? 'bg-white/10 text-slate-100'
                      : 'bg-white text-slate-500',
                  )}
                >
                  Opened {formatTimestamp(incident.firstSignalAt)}
                </span>
              </div>
            </button>
          ))
        )}
      </div>
    </section>
  )
}
