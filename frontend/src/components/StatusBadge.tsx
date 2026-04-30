import clsx from 'clsx'

import type { IncidentStatus } from '../types/api'

const statusStyles: Record<IncidentStatus, string> = {
  OPEN: 'bg-slate-900 text-white',
  INVESTIGATING: 'bg-sky-100 text-sky-700',
  RESOLVED: 'bg-emerald-100 text-emerald-700',
  CLOSED: 'bg-slate-200 text-slate-600',
}

export function StatusBadge({ status }: { status: IncidentStatus }) {
  return (
    <span
      className={clsx(
        'inline-flex rounded-full px-3 py-1 text-xs font-medium tracking-[0.12em] uppercase',
        statusStyles[status],
      )}
    >
      {status.replace('_', ' ')}
    </span>
  )
}
