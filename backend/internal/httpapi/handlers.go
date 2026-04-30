package httpapi

import (
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"strings"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"

	"github.com/saurabhdave/incident-management-system/backend/internal/app"
	"github.com/saurabhdave/incident-management-system/backend/internal/domain"
)

type Server struct {
	service *app.Service
}

func NewServer(service *app.Service) *Server {
	return &Server{service: service}
}

func (s *Server) Routes() http.Handler {
	router := chi.NewRouter()
	router.Use(middleware.RequestID)
	router.Use(middleware.RealIP)
	router.Use(middleware.Recoverer)
	router.Use(middleware.Timeout(30 * time.Second))
	router.Use(cors)

	router.Get("/", func(w http.ResponseWriter, _ *http.Request) {
		writeJSON(w, http.StatusOK, map[string]string{
			"service": "incident-management-system",
			"status":  "ok",
		})
	})
	router.Get("/health", s.handleHealth)

	router.Route("/api/v1", func(api chi.Router) {
		api.Post("/signals", s.handleIngestSignals)
		api.Get("/dashboard", s.handleDashboard)
		api.Get("/incidents/{id}", s.handleIncidentDetail)
		api.Patch("/incidents/{id}/status", s.handleTransitionStatus)
		api.Put("/incidents/{id}/rca", s.handleUpsertRCA)
	})

	return router
}

type ingestSignalsRequest struct {
	Signals []signalPayload `json:"signals"`
}

type signalPayload struct {
	ComponentID   string                 `json:"componentId"`
	ComponentType string                 `json:"componentType"`
	Summary       string                 `json:"summary"`
	Source        string                 `json:"source"`
	ObservedAt    time.Time              `json:"observedAt"`
	Payload       map[string]any         `json:"payload"`
	Labels        map[string]string      `json:"labels"`
	Metadata      map[string]interface{} `json:"metadata"`
}

type transitionRequest struct {
	Status string `json:"status"`
}

type rcaRequest struct {
	IncidentStart   time.Time `json:"incidentStart"`
	IncidentEnd     time.Time `json:"incidentEnd"`
	Category        string    `json:"category"`
	FixApplied      string    `json:"fixApplied"`
	PreventionSteps string    `json:"preventionSteps"`
}

func (s *Server) handleHealth(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, s.service.Health(r.Context()))
}

func (s *Server) handleDashboard(w http.ResponseWriter, r *http.Request) {
	snapshot, err := s.service.GetDashboard(r.Context())
	if err != nil {
		writeError(w, err)
		return
	}

	writeJSON(w, http.StatusOK, snapshot)
}

func (s *Server) handleIncidentDetail(w http.ResponseWriter, r *http.Request) {
	detail, err := s.service.GetIncidentDetail(r.Context(), chi.URLParam(r, "id"))
	if err != nil {
		writeError(w, err)
		return
	}

	writeJSON(w, http.StatusOK, detail)
}

func (s *Server) handleIngestSignals(w http.ResponseWriter, r *http.Request) {
	var request ingestSignalsRequest
	if err := decodeJSON(r, &request); err != nil {
		writeError(w, fmt.Errorf("%w: %v", domain.ErrValidation, err))
		return
	}

	signals := make([]domain.SignalInput, 0, len(request.Signals))
	for _, payload := range request.Signals {
		componentType, err := domain.ParseComponentType(payload.ComponentType)
		if err != nil {
			writeError(w, err)
			return
		}

		signal := domain.SignalInput{
			ComponentID:   payload.ComponentID,
			ComponentType: componentType,
			Summary:       payload.Summary,
			Source:        payload.Source,
			ObservedAt:    payload.ObservedAt,
			Payload:       payload.Payload,
			Labels:        payload.Labels,
			Metadata:      payload.Metadata,
		}

		if err := signal.Normalize(); err != nil {
			writeError(w, err)
			return
		}

		signals = append(signals, signal)
	}

	accepted, rejected, err := s.service.EnqueueSignals(signals)
	statusCode := http.StatusAccepted

	switch {
	case errors.Is(err, domain.ErrRateLimited):
		statusCode = http.StatusTooManyRequests
	case errors.Is(err, domain.ErrBackpressure):
		statusCode = http.StatusServiceUnavailable
	case err != nil:
		writeError(w, err)
		return
	}

	writeJSON(w, statusCode, map[string]any{
		"accepted":   accepted,
		"rejected":   rejected,
		"queueDepth": s.service.QueueDepth(),
		"message":    statusMessage(err),
	})
}

func (s *Server) handleTransitionStatus(w http.ResponseWriter, r *http.Request) {
	var request transitionRequest
	if err := decodeJSON(r, &request); err != nil {
		writeError(w, fmt.Errorf("%w: %v", domain.ErrValidation, err))
		return
	}

	next := domain.IncidentStatus(strings.ToUpper(strings.TrimSpace(request.Status)))
	updated, err := s.service.TransitionIncidentStatus(r.Context(), chi.URLParam(r, "id"), next)
	if err != nil {
		writeError(w, err)
		return
	}

	writeJSON(w, http.StatusOK, updated)
}

func (s *Server) handleUpsertRCA(w http.ResponseWriter, r *http.Request) {
	var request rcaRequest
	if err := decodeJSON(r, &request); err != nil {
		writeError(w, fmt.Errorf("%w: %v", domain.ErrValidation, err))
		return
	}

	category, err := domain.ParseRootCauseCategory(request.Category)
	if err != nil {
		writeError(w, err)
		return
	}

	savedRCA, item, err := s.service.SubmitRCA(r.Context(), chi.URLParam(r, "id"), domain.RCA{
		IncidentStart:   request.IncidentStart,
		IncidentEnd:     request.IncidentEnd,
		Category:        category,
		FixApplied:      request.FixApplied,
		PreventionSteps: request.PreventionSteps,
	})
	if err != nil {
		writeError(w, err)
		return
	}

	writeJSON(w, http.StatusOK, map[string]any{
		"rca":      savedRCA,
		"workItem": item,
	})
}

func decodeJSON(r *http.Request, destination any) error {
	defer r.Body.Close()

	decoder := json.NewDecoder(r.Body)
	decoder.DisallowUnknownFields()

	return decoder.Decode(destination)
}

func writeJSON(w http.ResponseWriter, statusCode int, payload any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(statusCode)

	encoder := json.NewEncoder(w)
	encoder.SetIndent("", "  ")
	_ = encoder.Encode(payload)
}

func writeError(w http.ResponseWriter, err error) {
	statusCode := http.StatusInternalServerError

	switch {
	case errors.Is(err, domain.ErrValidation):
		statusCode = http.StatusBadRequest
	case errors.Is(err, domain.ErrInvalidTransition):
		statusCode = http.StatusConflict
	case errors.Is(err, domain.ErrMissingRCA):
		statusCode = http.StatusUnprocessableEntity
	case errors.Is(err, domain.ErrNotFound):
		statusCode = http.StatusNotFound
	case errors.Is(err, domain.ErrRateLimited):
		statusCode = http.StatusTooManyRequests
	case errors.Is(err, domain.ErrBackpressure):
		statusCode = http.StatusServiceUnavailable
	}

	writeJSON(w, statusCode, map[string]string{
		"error": err.Error(),
	})
}

func statusMessage(err error) string {
	switch {
	case err == nil:
		return "signals accepted"
	case errors.Is(err, domain.ErrRateLimited):
		return "ingestion request rejected by rate limiter"
	case errors.Is(err, domain.ErrBackpressure):
		return "ingestion queue saturated; some signals were rejected"
	default:
		return err.Error()
	}
}

func cors(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Access-Control-Allow-Origin", "*")
		w.Header().Set("Access-Control-Allow-Methods", "GET,POST,PUT,PATCH,OPTIONS")
		w.Header().Set("Access-Control-Allow-Headers", "Content-Type")

		if r.Method == http.MethodOptions {
			w.WriteHeader(http.StatusNoContent)
			return
		}

		next.ServeHTTP(w, r)
	})
}
