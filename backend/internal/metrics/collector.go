package metrics

import (
	"context"
	"log"
	"sync"
	"sync/atomic"
	"time"
)

type Snapshot struct {
	AcceptedSignals  uint64
	ProcessedSignals uint64
	FailedWrites     uint64
	SignalsPerSec    float64
	ProcessedPerSec  float64
	QueueDepth       int
	GeneratedAt      time.Time
}

type Collector struct {
	accepted  atomic.Uint64
	processed atomic.Uint64
	failed    atomic.Uint64

	mu              sync.RWMutex
	signalsPerSec   float64
	processedPerSec float64
}

func NewCollector() *Collector {
	return &Collector{}
}

func (c *Collector) MarkAccepted(count int) {
	c.accepted.Add(uint64(count))
}

func (c *Collector) MarkProcessed() {
	c.processed.Add(1)
}

func (c *Collector) MarkFailed() {
	c.failed.Add(1)
}

func (c *Collector) Snapshot(queueDepth int) Snapshot {
	c.mu.RLock()
	defer c.mu.RUnlock()

	return Snapshot{
		AcceptedSignals:  c.accepted.Load(),
		ProcessedSignals: c.processed.Load(),
		FailedWrites:     c.failed.Load(),
		SignalsPerSec:    c.signalsPerSec,
		ProcessedPerSec:  c.processedPerSec,
		QueueDepth:       queueDepth,
		GeneratedAt:      time.Now().UTC(),
	}
}

func (c *Collector) Run(ctx context.Context, logger *log.Logger, queueDepth func() int) {
	ticker := time.NewTicker(5 * time.Second)
	defer ticker.Stop()

	var lastAccepted uint64
	var lastProcessed uint64

	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			accepted := c.accepted.Load()
			processed := c.processed.Load()

			signalsPerSec := float64(accepted-lastAccepted) / 5
			processedPerSec := float64(processed-lastProcessed) / 5

			c.mu.Lock()
			c.signalsPerSec = signalsPerSec
			c.processedPerSec = processedPerSec
			c.mu.Unlock()

			lastAccepted = accepted
			lastProcessed = processed

			logger.Printf(
				"throughput accepted=%.2f signals/sec processed=%.2f signals/sec queue_depth=%d failed_writes=%d",
				signalsPerSec,
				processedPerSec,
				queueDepth(),
				c.failed.Load(),
			)
		}
	}
}
