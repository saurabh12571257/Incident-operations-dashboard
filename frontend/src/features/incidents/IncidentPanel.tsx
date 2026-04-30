import clsx from 'clsx'
import {
  AlertTriangle,
  ArrowRight,
  ChevronRight,
  Database,
  FileWarning,
  Waves,
} from 'lucide-react'

import { SeverityPill } from '../../components/SeverityPill'
import { StatusBadge } from '../../components/StatusBadge'
import { formatRelative, formatTimestamp, numberOrDash } from '../../lib/format'
import type {
  IncidentDetailResponse,
  IncidentStatus,
  RCAInput,
} from '../../types/api'
import { RcaForm } from '../rca/RcaForm'

const nextStatusMap: Partial<Record<IncidentStatus, IncidentStatus>> = {
  OPEN: 'INVESTIGATING',
  INVESTIGATING: 'RESOLVED',
  RESOLVED: 'CLOSED',
}

export function IncidentPanel({
  detail,
  isLoading,
  mutationError,
  isStatusUpdating,
  isRcaSaving,
  onAdvanceStatus,
  onSubmitRca,
}: {
  detail?: IncidentDetailResponse
  isLoading: boolean
  mutationError?: string
  isStatusUpdating: boolean
  isRcaSaving: boolean
  onAdvanceStatus: (status: IncidentStatus) => void
  onSubmitRca: (payload: RCAInput) => Promise<void>
}) {
  if (isLoading) {
    return (
      <section className="rounded-[2rem] border border-white/70 bg-white/85 p-6 shadow-[0_24px_60px_-36px_rgba(15,23,37,0.42)]">
        <div className="animate-pulse space-y-4">
          <div className="h-8 w-64 rounded-full bg-slate-200" />
          <div className="h-28 rounded-3xl bg-slate-100" />
          <div className="h-56 rounded-3xl bg-slate-100" />
        </div>
      </section>
    )
  }

  if (!detail) {
    return (
      <section className="flex min-h-[560px] items-center justify-center rounded-[2rem] border border-dashed border-slate-300 bg-white/70 p-6 text-center text-slate-500">
        Select an incident from the feed to inspect raw signals, workflow state,
        and RCA.
      </section>
    )
  }

  const nextStatus = nextStatusMap[detail.workItem.status]
  const signalIcon =
    detail.workItem.componentType === 'RDBMS' ? (
      <Database className="h-5 w-5 text-rose-500" />
    ) : detail.workItem.componentType === 'CACHE' ? (
      <Waves className="h-5 w-5 text-amber-500" />
    ) : (
      <FileWarning className="h-5 w-5 text-sky-500" />
    )

  return (
    <section className="space-y-5">
      <article className="rounded-[2rem] border border-white/70 bg-white/85 p-6 shadow-[0_24px_60px_-36px_rgba(15,23,37,0.42)]">
        <div className="flex flex-col gap-5 xl:flex-row xl:items-start xl:justify-between">
          <div>
            <div className="flex flex-wrap items-center gap-3">
              <SeverityPill severity={detail.workItem.severity} />
              <StatusBadge status={detail.workItem.status} />
              <span className="inline-flex items-center gap-2 rounded-full bg-slate-100 px-3 py-1 text-xs font-medium text-slate-500">
                {signalIcon}
                {detail.workItem.componentType}
              </span>
            </div>

            <h2 className="mt-4 font-['Space_Grotesk'] text-3xl font-bold text-slate-900">
              {detail.workItem.title}
            </h2>
            <p className="mt-3 max-w-3xl text-sm leading-6 text-slate-600">
              {detail.workItem.summary}
            </p>

            <div className="mt-5 flex flex-wrap gap-3 text-sm text-slate-500">
              <span className="rounded-full bg-slate-100 px-3 py-2">
                {detail.workItem.componentId}
              </span>
              <span className="rounded-full bg-slate-100 px-3 py-2">
                {detail.workItem.signalCount} linked signals
              </span>
              <span className="rounded-full bg-slate-100 px-3 py-2">
                MTTR {numberOrDash(detail.workItem.mttrMinutes)} minutes
              </span>
            </div>
          </div>

          <div className="rounded-[1.75rem] border border-slate-200 bg-slate-50/90 p-5 xl:w-[22rem]">
            <p className="text-sm font-semibold text-slate-900">
              Workflow control
            </p>
            <p className="mt-1 text-sm text-slate-500">
              The state machine only allows forward motion through the incident
              lifecycle.
            </p>

            <div className="mt-5 flex items-center gap-2 text-xs font-semibold tracking-[0.14em] text-slate-500 uppercase">
              <span>{detail.workItem.status}</span>
              <ChevronRight className="h-4 w-4" />
              <span>{nextStatus || 'END'}</span>
            </div>

            <button
              type="button"
              disabled={!nextStatus || isStatusUpdating}
              onClick={() => nextStatus && onAdvanceStatus(nextStatus)}
              className={clsx(
                'mt-4 inline-flex w-full items-center justify-center gap-2 rounded-full px-5 py-3 text-sm font-semibold transition',
                !nextStatus || isStatusUpdating
                  ? 'cursor-not-allowed bg-slate-200 text-slate-400'
                  : 'bg-slate-900 text-white hover:bg-slate-800',
              )}
            >
              {isStatusUpdating ? 'Updating...' : 'Advance status'}
              <ArrowRight className="h-4 w-4" />
            </button>

            {mutationError ? (
              <div className="mt-4 flex items-start gap-2 rounded-2xl border border-rose-200 bg-rose-50 px-4 py-3 text-sm text-rose-700">
                <AlertTriangle className="mt-0.5 h-4 w-4 shrink-0" />
                <span>{mutationError}</span>
              </div>
            ) : null}
          </div>
        </div>

        <div className="mt-6 grid gap-4 md:grid-cols-3">
          <StatCard
            label="First signal"
            value={formatTimestamp(detail.workItem.firstSignalAt)}
          />
          <StatCard
            label="Last signal"
            value={formatTimestamp(detail.workItem.lastSignalAt)}
          />
          <StatCard
            label="Last activity"
            value={formatRelative(detail.workItem.lastSignalAt)}
          />
        </div>
      </article>

      <article className="rounded-[2rem] border border-white/70 bg-white/85 p-6 shadow-[0_24px_60px_-36px_rgba(15,23,37,0.42)]">
        <div className="mb-5">
          <p className="text-sm font-semibold text-slate-900">
            Signal audit log
          </p>
          <p className="text-sm text-slate-500">
            Raw payloads are sourced from the NoSQL audit store.
          </p>
        </div>

        <div className="space-y-3">
          {detail.signals.map((signal) => (
            <article
              key={signal.id}
              className="rounded-[1.6rem] border border-slate-200 bg-slate-50/80 p-4"
            >
              <div className="flex flex-wrap items-center justify-between gap-3">
                <p className="text-sm font-semibold text-slate-900">
                  {signal.summary}
                </p>
                <p className="text-xs text-slate-500">
                  {formatTimestamp(signal.observedAt)}
                </p>
              </div>
              <div className="mt-3 flex flex-wrap gap-2 text-xs text-slate-500">
                <span className="rounded-full bg-white px-3 py-1">
                  {signal.source}
                </span>
                <span className="rounded-full bg-white px-3 py-1">
                  {signal.componentId}
                </span>
              </div>
              <pre className="mt-4 overflow-x-auto rounded-2xl bg-slate-900 px-4 py-3 text-xs leading-6 text-slate-200">
                {JSON.stringify(signal.payload, null, 2)}
              </pre>
            </article>
          ))}
        </div>
      </article>

      <article className="grid gap-5 xl:grid-cols-[1.35fr_0.95fr]">
        <div className="rounded-[2rem] border border-white/70 bg-white/85 p-6 shadow-[0_24px_60px_-36px_rgba(15,23,37,0.42)]">
          <p className="text-sm font-semibold text-slate-900">
            Transition history
          </p>
          <div className="mt-5 space-y-4">
            {detail.transitions.length === 0 ? (
              <p className="rounded-2xl bg-slate-50 px-4 py-5 text-sm text-slate-500">
                No transitions yet. This incident is still at its initial state.
              </p>
            ) : (
              detail.transitions.map((transition) => (
                <div
                  key={`${transition.workItemId}-${transition.changedAt}-${transition.toStatus}`}
                  className="flex items-center justify-between gap-4 rounded-2xl border border-slate-200 bg-slate-50 px-4 py-4"
                >
                  <div className="flex items-center gap-3 text-sm">
                    <span className="rounded-full bg-white px-3 py-1 text-slate-500">
                      {transition.fromStatus}
                    </span>
                    <ArrowRight className="h-4 w-4 text-slate-400" />
                    <span className="rounded-full bg-slate-900 px-3 py-1 text-white">
                      {transition.toStatus}
                    </span>
                  </div>
                  <p className="text-xs text-slate-500">
                    {formatTimestamp(transition.changedAt)}
                  </p>
                </div>
              ))
            )}
          </div>
        </div>

        <RcaForm
          incident={detail.workItem}
          rca={detail.rca}
          isSaving={isRcaSaving}
          onSubmit={onSubmitRca}
        />
      </article>
    </section>
  )
}

function StatCard({ label, value }: { label: string; value: string }) {
  return (
    <div className="rounded-[1.5rem] border border-slate-200 bg-slate-50/80 p-4">
      <p className="text-xs font-semibold tracking-[0.16em] text-slate-500 uppercase">
        {label}
      </p>
      <p className="mt-2 text-sm font-medium text-slate-900">{value}</p>
    </div>
  )
}
