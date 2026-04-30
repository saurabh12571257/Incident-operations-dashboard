export type Severity = 'P0' | 'P1' | 'P2' | 'P3'

export type IncidentStatus = 'OPEN' | 'INVESTIGATING' | 'RESOLVED' | 'CLOSED'

export type RootCauseCategory =
  | 'INFRASTRUCTURE'
  | 'DEPLOYMENT'
  | 'CONFIGURATION'
  | 'DEPENDENCY'
  | 'CAPACITY'
  | 'APPLICATION_BUG'

export interface WorkItem {
  id: string
  componentId: string
  componentType: string
  title: string
  summary: string
  severity: Severity
  status: IncidentStatus
  alertChannel: string
  alertStrategy: string
  signalCount: number
  firstSignalAt: string
  lastSignalAt: string
  mttrMinutes?: number | null
  createdAt: string
  updatedAt: string
}

export interface AggregationPoint {
  bucketStart: string
  severity: Severity
  componentType: string
  signalCount: number
}

export interface DashboardResponse {
  summary: {
    activeIncidents: number
    bySeverity: Record<Severity, number>
    queueDepth: number
    signalsPerSec: number
    processedPerSec: number
    failedWrites: number
    generatedAt: string
  }
  incidents: WorkItem[]
  timeseries: AggregationPoint[]
}

export interface RCARecord {
  id: string
  workItemId: string
  incidentStart: string
  incidentEnd: string
  category: RootCauseCategory
  fixApplied: string
  preventionSteps: string
  submittedAt: string
  updatedAt: string
}

export interface SignalRecord {
  id: string
  workItemId: string
  componentId: string
  componentType: string
  summary: string
  source: string
  observedAt: string
  payload: Record<string, unknown>
  labels?: Record<string, string>
  metadata?: Record<string, unknown>
  createdAt: string
}

export interface StateTransition {
  workItemId: string
  fromStatus: IncidentStatus
  toStatus: IncidentStatus
  changedAt: string
}

export interface IncidentDetailResponse {
  workItem: WorkItem
  rca?: RCARecord
  signals: SignalRecord[]
  transitions: StateTransition[]
}

export interface RCAInput {
  incidentStart: string
  incidentEnd: string
  category: RootCauseCategory
  fixApplied: string
  preventionSteps: string
}
