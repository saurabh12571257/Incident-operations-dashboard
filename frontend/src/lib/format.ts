import { format, formatDistanceToNowStrict, parseISO } from 'date-fns'

export function formatTimestamp(value: string) {
  return format(parseISO(value), 'dd MMM yyyy, HH:mm')
}

export function formatRelative(value: string) {
  return formatDistanceToNowStrict(parseISO(value), { addSuffix: true })
}

export function toDateTimeLocal(value?: string) {
  if (!value) {
    return ''
  }

  return format(parseISO(value), "yyyy-MM-dd'T'HH:mm")
}

export function numberOrDash(value?: number | null) {
  if (value === null || value === undefined) {
    return '-'
  }

  return String(value)
}

export function roundMetric(value: number) {
  return value.toFixed(value >= 100 ? 0 : 1)
}
