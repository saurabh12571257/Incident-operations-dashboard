import type { ReactNode } from 'react'

export function MetricCard({
  eyebrow,
  value,
  detail,
  accent,
}: {
  eyebrow: string
  value: string
  detail: ReactNode
  accent: ReactNode
}) {
  return (
    <article className="rounded-3xl border border-white/70 bg-white/85 p-5 shadow-[0_24px_60px_-36px_rgba(15,23,37,0.42)] backdrop-blur">
      <div className="flex items-start justify-between gap-4">
        <div>
          <p className="text-[0.7rem] font-semibold tracking-[0.22em] text-slate-500 uppercase">
            {eyebrow}
          </p>
          <p className="mt-3 font-['Space_Grotesk'] text-3xl font-bold text-slate-900">
            {value}
          </p>
        </div>
        <div>{accent}</div>
      </div>
      <div className="mt-4 text-sm text-slate-500">{detail}</div>
    </article>
  )
}
