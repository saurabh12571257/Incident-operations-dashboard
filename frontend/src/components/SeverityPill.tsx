import clsx from 'clsx'

import type { Severity } from '../types/api'

const severityStyles: Record<Severity, string> = {
  P0: 'bg-rose-50 text-rose-700 ring-rose-200',
  P1: 'bg-orange-50 text-orange-700 ring-orange-200',
  P2: 'bg-amber-50 text-amber-700 ring-amber-200',
  P3: 'bg-teal-50 text-teal-700 ring-teal-200',
}

export function SeverityPill({ severity }: { severity: Severity }) {
  return (
    <span
      className={clsx(
        'inline-flex rounded-full px-2.5 py-1 text-xs font-semibold tracking-[0.18em] uppercase ring-1 ring-inset',
        severityStyles[severity],
      )}
    >
      {severity}
    </span>
  )
}
