import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query'
import { Activity, Flame, Gauge, ShieldAlert } from 'lucide-react'
import { startTransition, useDeferredValue, useEffect, useState } from 'react'
import { useNavigate, useParams } from 'react-router-dom'

import { MetricCard } from '../../components/MetricCard'
import { TimeseriesChart } from '../../components/TimeseriesChart'
import { roundMetric } from '../../lib/format'
import { ApiError } from '../../lib/http'
import type { IncidentStatus, RCAInput, Severity } from '../../types/api'
import { IncidentFeed } from '../incidents/IncidentFeed'
import { IncidentPanel } from '../incidents/IncidentPanel'
import {
  getDashboard,
  getIncidentDetail,
  submitRca,
  updateIncidentStatus,
} from './api'

export function DashboardPage() {
  const navigate = useNavigate()
  const { incidentId } = useParams()
  const queryClient = useQueryClient()

  const [search, setSearch] = useState('')
  const [severityFilter, setSeverityFilter] = useState<Severity | 'ALL'>('ALL')
  const deferredSearch = useDeferredValue(search)
  const [mutationError, setMutationError] = useState<string>()

  const dashboardQuery = useQuery({
    queryKey: ['dashboard'],
    queryFn: getDashboard,
    refetchInterval: 5_000,
  })

  const sourceIncidents = dashboardQuery.data?.incidents || []
  const normalizedSearch = deferredSearch.trim().toLowerCase()
  const filteredIncidents = sourceIncidents.filter((incident) => {
    const matchesSeverity =
      severityFilter === 'ALL' ? true : incident.severity === severityFilter

    if (!matchesSeverity) {
      return false
    }

    if (!normalizedSearch) {
      return true
    }

    return [
      incident.componentId,
      incident.title,
      incident.summary,
      incident.componentType,
    ]
      .join(' ')
      .toLowerCase()
      .includes(normalizedSearch)
  })

  useEffect(() => {
    if (!incidentId && filteredIncidents[0]) {
      startTransition(() => {
        navigate(`/incidents/${filteredIncidents[0].id}`, { replace: true })
      })
    }
  }, [filteredIncidents, incidentId, navigate])

  const detailQuery = useQuery({
    queryKey: ['incident', incidentId],
    queryFn: () => getIncidentDetail(incidentId!),
    enabled: Boolean(incidentId),
    refetchInterval: 4_000,
  })

  const statusMutation = useMutation({
    mutationFn: (status: IncidentStatus) =>
      updateIncidentStatus(incidentId!, status),
    onSuccess: async () => {
      setMutationError(undefined)
      await Promise.all([
        queryClient.invalidateQueries({ queryKey: ['dashboard'] }),
        queryClient.invalidateQueries({ queryKey: ['incident', incidentId] }),
      ])
    },
    onError: (error) => {
      setMutationError(
        error instanceof ApiError
          ? error.message
          : 'Unable to update incident status.',
      )
    },
  })

  const rcaMutation = useMutation({
    mutationFn: (payload: RCAInput) => submitRca(incidentId!, payload),
    onSuccess: async () => {
      setMutationError(undefined)
      await Promise.all([
        queryClient.invalidateQueries({ queryKey: ['dashboard'] }),
        queryClient.invalidateQueries({ queryKey: ['incident', incidentId] }),
      ])
    },
    onError: (error) => {
      setMutationError(
        error instanceof ApiError ? error.message : 'Unable to save RCA.',
      )
    },
  })

  const summary = dashboardQuery.data?.summary

  return (
    <main className="min-h-screen px-4 py-6 text-slate-900 sm:px-6 xl:px-8">
      <div className="mx-auto max-w-[1560px]">
        <section className="rounded-[2.5rem] border border-white/70 bg-white/80 p-6 shadow-[0_24px_80px_-48px_rgba(15,23,37,0.55)] backdrop-blur sm:p-8">
          <div className="flex flex-col gap-8 xl:flex-row xl:items-end xl:justify-between">
            <div className="max-w-3xl">
              <p className="text-[0.72rem] font-semibold tracking-[0.24em] text-teal-700 uppercase">
                Mission-Critical IMS
              </p>
              <h1 className="mt-4 font-['Space_Grotesk'] text-4xl font-bold tracking-tight text-slate-950 sm:text-5xl">
                Incident operations dashboard built for noisy distributed
                systems.
              </h1>
              <p className="mt-4 max-w-2xl text-sm leading-7 text-slate-600 sm:text-base">
                Async ingestion, debounced work items, live responder workflow,
                and mandatory RCA enforcement in one operator-friendly view.
              </p>
            </div>

            <div className="grid gap-3 sm:grid-cols-2 xl:w-[30rem]">
              <MetricCard
                eyebrow="Active incidents"
                value={String(summary?.activeIncidents ?? 0)}
                detail="Backed by Redis for fast refreshes without hitting the transactional store."
                accent={<ShieldAlert className="h-8 w-8 text-rose-500" />}
              />
              <MetricCard
                eyebrow="Signals / sec"
                value={roundMetric(summary?.signalsPerSec ?? 0)}
                detail={`Queue depth ${summary?.queueDepth ?? 0} · Failed writes ${summary?.failedWrites ?? 0}`}
                accent={<Gauge className="h-8 w-8 text-teal-500" />}
              />
            </div>
          </div>
        </section>

        <section className="mt-6 grid gap-4 md:grid-cols-3 xl:grid-cols-4">
          <MetricCard
            eyebrow="P0"
            value={String(summary?.bySeverity?.P0 ?? 0)}
            detail="Highest-priority incidents requiring primary responder escalation."
            accent={<Flame className="h-8 w-8 text-rose-500" />}
          />
          <MetricCard
            eyebrow="P1"
            value={String(summary?.bySeverity?.P1 ?? 0)}
            detail="Runtime-impacting incidents tied to APIs, MCP hosts, and queues."
            accent={<Activity className="h-8 w-8 text-orange-500" />}
          />
          <MetricCard
            eyebrow="P2"
            value={String(summary?.bySeverity?.P2 ?? 0)}
            detail="Degraded but recoverable failures, often cache or dependency related."
            accent={<ShieldAlert className="h-8 w-8 text-amber-500" />}
          />
          <MetricCard
            eyebrow="Processed / sec"
            value={roundMetric(summary?.processedPerSec ?? 0)}
            detail="Worker pool throughput after retries, debouncing, and persistence updates."
            accent={<Gauge className="h-8 w-8 text-sky-500" />}
          />
        </section>

        <section className="mt-6">
          <TimeseriesChart points={dashboardQuery.data?.timeseries || []} />
        </section>

        <section className="mt-6 grid gap-6 xl:grid-cols-[0.72fr_1.28fr]">
          <IncidentFeed
            incidents={filteredIncidents}
            selectedId={incidentId}
            search={search}
            severityFilter={severityFilter}
            isRefreshing={dashboardQuery.isFetching}
            onSelect={(nextIncidentId) =>
              startTransition(() => {
                navigate(`/incidents/${nextIncidentId}`)
              })
            }
            onSearchChange={setSearch}
            onSeverityChange={setSeverityFilter}
          />

          <IncidentPanel
            detail={detailQuery.data}
            isLoading={detailQuery.isLoading}
            mutationError={mutationError}
            isStatusUpdating={statusMutation.isPending}
            isRcaSaving={rcaMutation.isPending}
            onAdvanceStatus={(status) => statusMutation.mutate(status)}
            onSubmitRca={(payload) =>
              rcaMutation.mutateAsync(payload).then(() => undefined)
            }
          />
        </section>
      </div>
    </main>
  )
}
