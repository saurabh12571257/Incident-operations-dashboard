package main

import (
	"bytes"
	"encoding/json"
	"flag"
	"fmt"
	"math/rand"
	"net/http"
	"sync"
	"sync/atomic"
	"time"
)

type signalPayload struct {
	ComponentID   string                 `json:"componentId"`
	ComponentType string                 `json:"componentType"`
	Summary       string                 `json:"summary"`
	Source        string                 `json:"source"`
	ObservedAt    time.Time              `json:"observedAt"`
	Payload       map[string]any         `json:"payload"`
	Labels        map[string]string      `json:"labels"`
	Metadata      map[string]interface{} `json:"metadata,omitempty"`
}

type requestPayload struct {
	Signals []signalPayload `json:"signals"`
}

func main() {
	target := flag.String("target", "http://localhost:8080/api/v1/signals", "ingestion endpoint")
	workers := flag.Int("workers", 10, "number of concurrent workers")
	requests := flag.Int("requests", 100, "number of requests per worker")
	batchSize := flag.Int("batch-size", 100, "signals per request")
	componentCount := flag.Int("components", 12, "number of rotating component IDs")
	flag.Parse()

	if *workers < 1 || *requests < 1 || *batchSize < 1 || *componentCount < 1 {
		panic("workers, requests, batch-size, and components must all be >= 1")
	}

	client := &http.Client{Timeout: 15 * time.Second}

	var accepted atomic.Int64
	var failures atomic.Int64
	var rateLimited atomic.Int64
	var backpressured atomic.Int64

	start := time.Now()

	var wg sync.WaitGroup
	for workerID := 0; workerID < *workers; workerID++ {
		wg.Add(1)

		go func(id int) {
			defer wg.Done()

			random := rand.New(rand.NewSource(time.Now().UnixNano() + int64(id)))

			for requestIndex := 0; requestIndex < *requests; requestIndex++ {
				payload := requestPayload{
					Signals: make([]signalPayload, 0, *batchSize),
				}

				for signalIndex := 0; signalIndex < *batchSize; signalIndex++ {
					componentNumber := (id + requestIndex + signalIndex) % *componentCount
					componentType, summary := sampleComponent(componentNumber)
					payload.Signals = append(payload.Signals, signalPayload{
						ComponentID:   fmt.Sprintf("%s_%02d", componentType, componentNumber),
						ComponentType: componentType,
						Summary:       summary,
						Source:        "loadgen",
						ObservedAt:    time.Now().UTC(),
						Payload: map[string]any{
							"latencyMs":  200 + random.Intn(8000),
							"errorRate":  random.Float64(),
							"workerId":   id,
							"requestSeq": requestIndex,
						},
						Labels: map[string]string{
							"environment": "load-test",
							"worker":      fmt.Sprintf("%d", id),
						},
					})
				}

				body, err := json.Marshal(payload)
				if err != nil {
					failures.Add(int64(*batchSize))
					continue
				}

				request, err := http.NewRequest(http.MethodPost, *target, bytes.NewReader(body))
				if err != nil {
					failures.Add(int64(*batchSize))
					continue
				}
				request.Header.Set("Content-Type", "application/json")

				response, err := client.Do(request)
				if err != nil {
					failures.Add(int64(*batchSize))
					continue
				}

				var result struct {
					Accepted int `json:"accepted"`
					Rejected int `json:"rejected"`
				}
				_ = json.NewDecoder(response.Body).Decode(&result)
				_ = response.Body.Close()

				accepted.Add(int64(result.Accepted))
				failures.Add(int64(result.Rejected))

				switch response.StatusCode {
				case http.StatusTooManyRequests:
					rateLimited.Add(int64(result.Rejected))
				case http.StatusServiceUnavailable:
					backpressured.Add(int64(result.Rejected))
				}
			}
		}(workerID + 1)
	}

	wg.Wait()

	duration := time.Since(start)
	totalSent := int64(*workers * *requests * *batchSize)
	signalsPerSec := float64(accepted.Load()) / duration.Seconds()

	fmt.Printf("loadgen finished in %s\n", duration.Round(time.Millisecond))
	fmt.Printf("total_sent=%d accepted=%d rejected=%d rate_limited=%d backpressured=%d\n",
		totalSent,
		accepted.Load(),
		failures.Load(),
		rateLimited.Load(),
		backpressured.Load(),
	)
	fmt.Printf("effective_accepted_signals_per_sec=%.2f\n", signalsPerSec)
}

func sampleComponent(index int) (componentType string, summary string) {
	switch index % 5 {
	case 0:
		return "RDBMS", "Primary database latency exceeded SLO"
	case 1:
		return "MCP_HOST", "Tool execution timed out across the runtime host"
	case 2:
		return "CACHE", "Hot cache eviction storm reduced hit rate"
	case 3:
		return "API", "Public API 5xx rate increased sharply"
	default:
		return "ASYNC_QUEUE", "Queue consumer lag is rising faster than drain capacity"
	}
}
