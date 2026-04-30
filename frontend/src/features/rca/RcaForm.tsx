import { useEffect } from 'react'
import { useForm } from 'react-hook-form'

import { toDateTimeLocal } from '../../lib/format'
import type {
  RCAInput,
  RCARecord,
  RootCauseCategory,
  WorkItem,
} from '../../types/api'

const categories: RootCauseCategory[] = [
  'INFRASTRUCTURE',
  'DEPLOYMENT',
  'CONFIGURATION',
  'DEPENDENCY',
  'CAPACITY',
  'APPLICATION_BUG',
]

interface FormValues {
  incidentStart: string
  incidentEnd: string
  category: RootCauseCategory
  fixApplied: string
  preventionSteps: string
}

export function RcaForm({
  incident,
  rca,
  isSaving,
  onSubmit,
}: {
  incident: WorkItem
  rca?: RCARecord
  isSaving: boolean
  onSubmit: (payload: RCAInput) => Promise<void>
}) {
  const { handleSubmit, register, reset } = useForm<FormValues>({
    defaultValues: buildDefaults(incident, rca),
  })

  useEffect(() => {
    reset(buildDefaults(incident, rca))
  }, [incident, rca, reset])

  return (
    <form
      onSubmit={handleSubmit(async (values) => {
        await onSubmit({
          incidentStart: new Date(values.incidentStart).toISOString(),
          incidentEnd: new Date(values.incidentEnd).toISOString(),
          category: values.category,
          fixApplied: values.fixApplied,
          preventionSteps: values.preventionSteps,
        })
      })}
      className="space-y-4 rounded-[2rem] border border-slate-200 bg-slate-50/85 p-5"
    >
      <div>
        <p className="text-sm font-semibold text-slate-900">
          Root cause analysis
        </p>
        <p className="mt-1 text-sm text-slate-500">
          Closure is blocked until a complete RCA exists.
        </p>
      </div>

      <div className="grid gap-4 md:grid-cols-2">
        <label className="space-y-2 text-sm text-slate-600">
          <span>Incident start</span>
          <input
            type="datetime-local"
            {...register('incidentStart', { required: true })}
            className="w-full rounded-2xl border border-slate-200 bg-white px-4 py-3 text-slate-900 ring-0 outline-none"
          />
        </label>

        <label className="space-y-2 text-sm text-slate-600">
          <span>Incident end</span>
          <input
            type="datetime-local"
            {...register('incidentEnd', { required: true })}
            className="w-full rounded-2xl border border-slate-200 bg-white px-4 py-3 text-slate-900 ring-0 outline-none"
          />
        </label>
      </div>

      <label className="space-y-2 text-sm text-slate-600">
        <span>Root cause category</span>
        <select
          {...register('category', { required: true })}
          className="w-full rounded-2xl border border-slate-200 bg-white px-4 py-3 text-slate-900 ring-0 outline-none"
        >
          {categories.map((category) => (
            <option key={category} value={category}>
              {category.replaceAll('_', ' ')}
            </option>
          ))}
        </select>
      </label>

      <label className="space-y-2 text-sm text-slate-600">
        <span>Fix applied</span>
        <textarea
          rows={4}
          {...register('fixApplied', { required: true })}
          className="w-full rounded-2xl border border-slate-200 bg-white px-4 py-3 text-slate-900 ring-0 outline-none"
        />
      </label>

      <label className="space-y-2 text-sm text-slate-600">
        <span>Prevention steps</span>
        <textarea
          rows={4}
          {...register('preventionSteps', { required: true })}
          className="w-full rounded-2xl border border-slate-200 bg-white px-4 py-3 text-slate-900 ring-0 outline-none"
        />
      </label>

      <button
        type="submit"
        disabled={isSaving}
        className="inline-flex items-center rounded-full bg-slate-900 px-5 py-3 text-sm font-semibold text-white transition hover:bg-slate-800 disabled:cursor-not-allowed disabled:bg-slate-400"
      >
        {isSaving ? 'Saving RCA...' : 'Save RCA'}
      </button>
    </form>
  )
}

function buildDefaults(incident: WorkItem, rca?: RCARecord): FormValues {
  return {
    incidentStart: toDateTimeLocal(
      rca?.incidentStart || incident.firstSignalAt,
    ),
    incidentEnd: toDateTimeLocal(rca?.incidentEnd || incident.lastSignalAt),
    category: rca?.category || 'INFRASTRUCTURE',
    fixApplied: rca?.fixApplied || '',
    preventionSteps: rca?.preventionSteps || '',
  }
}
