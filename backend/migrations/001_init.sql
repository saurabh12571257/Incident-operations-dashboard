CREATE TABLE IF NOT EXISTS work_items (
    id TEXT PRIMARY KEY,
    component_id TEXT NOT NULL,
    component_type TEXT NOT NULL,
    title TEXT NOT NULL,
    summary TEXT NOT NULL,
    severity TEXT NOT NULL,
    status TEXT NOT NULL,
    alert_channel TEXT NOT NULL,
    alert_strategy TEXT NOT NULL,
    signal_count INTEGER NOT NULL DEFAULT 1,
    first_signal_at TIMESTAMPTZ NOT NULL,
    last_signal_at TIMESTAMPTZ NOT NULL,
    mttr_minutes INTEGER,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE UNIQUE INDEX IF NOT EXISTS uq_work_items_active_component
    ON work_items (component_id)
    WHERE status <> 'CLOSED';

CREATE INDEX IF NOT EXISTS idx_work_items_status ON work_items (status);
CREATE INDEX IF NOT EXISTS idx_work_items_severity ON work_items (severity);

CREATE TABLE IF NOT EXISTS rcas (
    id TEXT PRIMARY KEY,
    work_item_id TEXT NOT NULL UNIQUE REFERENCES work_items(id) ON DELETE CASCADE,
    incident_start TIMESTAMPTZ NOT NULL,
    incident_end TIMESTAMPTZ NOT NULL,
    category TEXT NOT NULL,
    fix_applied TEXT NOT NULL,
    prevention_steps TEXT NOT NULL,
    submitted_at TIMESTAMPTZ NOT NULL,
    updated_at TIMESTAMPTZ NOT NULL
);

CREATE TABLE IF NOT EXISTS work_item_transitions (
    id BIGSERIAL PRIMARY KEY,
    work_item_id TEXT NOT NULL REFERENCES work_items(id) ON DELETE CASCADE,
    from_status TEXT NOT NULL,
    to_status TEXT NOT NULL,
    changed_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX IF NOT EXISTS idx_work_item_transitions_work_item
    ON work_item_transitions (work_item_id, changed_at);

CREATE TABLE IF NOT EXISTS signal_aggregations (
    bucket_start TIMESTAMPTZ NOT NULL,
    severity TEXT NOT NULL,
    component_type TEXT NOT NULL,
    signal_count INTEGER NOT NULL DEFAULT 0,
    PRIMARY KEY (bucket_start, severity, component_type)
);
