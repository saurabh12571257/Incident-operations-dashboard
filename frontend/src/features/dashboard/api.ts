import { apiFetch } from '../../lib/http'
import type {
  DashboardResponse,
  IncidentDetailResponse,
  IncidentStatus,
  RCAInput,
  RCARecord,
  WorkItem,
} from '../../types/api'

export function getDashboard() {
  return apiFetch<DashboardResponse>('/dashboard')
}

export function getIncidentDetail(incidentId: string) {
  return apiFetch<IncidentDetailResponse>(`/incidents/${incidentId}`)
}

export function updateIncidentStatus(
  incidentId: string,
  status: IncidentStatus,
) {
  return apiFetch<WorkItem>(`/incidents/${incidentId}/status`, {
    method: 'PATCH',
    body: JSON.stringify({ status }),
  })
}

export function submitRca(incidentId: string, payload: RCAInput) {
  return apiFetch<{ rca: RCARecord; workItem: WorkItem }>(
    `/incidents/${incidentId}/rca`,
    {
      method: 'PUT',
      body: JSON.stringify(payload),
    },
  )
}
