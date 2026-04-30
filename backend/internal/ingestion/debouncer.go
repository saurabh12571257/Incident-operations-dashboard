package ingestion

import (
	"sync"

	"github.com/saurabhdave/incident-management-system/backend/internal/domain"
)

type Debouncer struct {
	active sync.Map
}

func NewDebouncer() *Debouncer {
	return &Debouncer{}
}

func (d *Debouncer) Register(item domain.WorkItem) {
	if item.ComponentID == "" {
		return
	}

	d.active.Store(item.ComponentID, item)
}

func (d *Debouncer) Lookup(componentID string) (*domain.WorkItem, bool) {
	value, ok := d.active.Load(componentID)
	if !ok {
		return nil, false
	}

	item, ok := value.(domain.WorkItem)
	if !ok || !item.Active() {
		d.active.Delete(componentID)
		return nil, false
	}

	copy := item
	return &copy, true
}

func (d *Debouncer) Clear(componentID string) {
	d.active.Delete(componentID)
}
