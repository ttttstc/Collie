package kernel

import (
	"encoding/json"
	"errors"
	"io"
	"net/http"
)

// Health is the Kernel liveness response.
type Health struct {
	Status  string `json:"status"`
	Version string `json:"version"`
}

// KernelInfo is stable process metadata exposed to the desktop.
type KernelInfo struct {
	Status      string `json:"status"`
	LaunchCount int    `json:"launch_count"`
}

// Bootstrap is the desktop's initial authoritative snapshot.
type Bootstrap struct {
	Settings Settings       `json:"settings"`
	Kernel   KernelInfo     `json:"kernel"`
	Missions []MissionDraft `json:"missions"`
}

// Server exposes the Kernel's local HTTP interface.
type Server struct {
	store    *Store
	shutdown func()
}

// Option configures a Server.
type Option func(*Server)

// WithShutdown registers the process shutdown action.
func WithShutdown(shutdown func()) Option {
	return func(server *Server) {
		server.shutdown = shutdown
	}
}

// NewServer creates the local Kernel HTTP server.
func NewServer(store *Store, options ...Option) *Server {
	server := &Server{store: store}
	for _, option := range options {
		option(server)
	}
	return server
}

// Handler returns the complete local HTTP interface.
func (s *Server) Handler() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /health", s.health)
	mux.HandleFunc("GET /api/bootstrap", s.bootstrap)
	mux.HandleFunc("PUT /api/settings", s.updateSettings)
	mux.HandleFunc("POST /api/shutdown", s.stop)
	mux.HandleFunc("GET /api/missions", s.listMissions)
	mux.HandleFunc("POST /api/missions", s.createMission)
	mux.HandleFunc("GET /api/missions/{missionID}", s.getMission)
	mux.HandleFunc("PUT /api/missions/{missionID}", s.updateMission)
	mux.HandleFunc("GET /api/missions/{missionID}/events", s.listMissionEvents)
	return mux
}

func (s *Server) health(writer http.ResponseWriter, _ *http.Request) {
	writeJSON(writer, http.StatusOK, Health{Status: "running", Version: "dev"})
}

func (s *Server) bootstrap(writer http.ResponseWriter, _ *http.Request) {
	settings, err := s.store.Settings()
	if err != nil {
		writeError(writer, err)
		return
	}
	launchCount, err := s.store.LaunchCount()
	if err != nil {
		writeError(writer, err)
		return
	}
	missions, err := s.store.ListMissionDrafts()
	if err != nil {
		writeError(writer, err)
		return
	}
	writeJSON(writer, http.StatusOK, Bootstrap{
		Settings: settings,
		Kernel: KernelInfo{
			Status:      "running",
			LaunchCount: launchCount,
		},
		Missions: missions,
	})
}

func (s *Server) updateSettings(writer http.ResponseWriter, request *http.Request) {
	var settings Settings
	decoder := json.NewDecoder(io.LimitReader(request.Body, 64<<10))
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(&settings); err != nil {
		writeJSON(writer, http.StatusBadRequest, map[string]string{"error": "invalid settings"})
		return
	}
	if settings.Language != "zh-CN" && settings.Language != "en" {
		writeJSON(writer, http.StatusBadRequest, map[string]string{"error": "unsupported language"})
		return
	}
	if err := s.store.UpdateSettings(settings); err != nil {
		writeError(writer, err)
		return
	}
	writeJSON(writer, http.StatusOK, settings)
}

func (s *Server) stop(writer http.ResponseWriter, _ *http.Request) {
	if s.shutdown == nil {
		writeJSON(writer, http.StatusNotImplemented, map[string]string{"error": "shutdown is not configured"})
		return
	}
	writeJSON(writer, http.StatusAccepted, map[string]string{"status": "stopping"})
	go s.shutdown()
}

func (s *Server) createMission(writer http.ResponseWriter, request *http.Request) {
	var input MissionDraftInput
	decoder := json.NewDecoder(io.LimitReader(request.Body, 256<<10))
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(&input); err != nil {
		writeJSON(writer, http.StatusBadRequest, map[string]string{"error": "invalid mission"})
		return
	}
	if input.Title == "" ||
		input.Objective == "" ||
		input.Scope == "" ||
		len(input.CompletionRequirements) == 0 {
		writeJSON(writer, http.StatusBadRequest, map[string]string{"error": "incomplete mission"})
		return
	}
	mission, err := s.store.CreateMissionDraft(input)
	if err != nil {
		writeError(writer, err)
		return
	}
	writeJSON(writer, http.StatusCreated, mission)
}

func (s *Server) listMissions(writer http.ResponseWriter, _ *http.Request) {
	missions, err := s.store.ListMissionDrafts()
	if err != nil {
		writeError(writer, err)
		return
	}
	writeJSON(writer, http.StatusOK, missions)
}

func (s *Server) getMission(writer http.ResponseWriter, request *http.Request) {
	mission, err := s.store.GetMissionDraft(request.PathValue("missionID"))
	if errors.Is(err, ErrMissionNotFound) {
		writeJSON(writer, http.StatusNotFound, map[string]string{"error": "mission not found"})
		return
	}
	if err != nil {
		writeError(writer, err)
		return
	}
	writeJSON(writer, http.StatusOK, mission)
}

func (s *Server) updateMission(writer http.ResponseWriter, request *http.Request) {
	var input MissionDraftInput
	decoder := json.NewDecoder(io.LimitReader(request.Body, 256<<10))
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(&input); err != nil {
		writeJSON(writer, http.StatusBadRequest, map[string]string{"error": "invalid mission"})
		return
	}
	if input.Title == "" ||
		input.Objective == "" ||
		input.Scope == "" ||
		len(input.CompletionRequirements) == 0 {
		writeJSON(writer, http.StatusBadRequest, map[string]string{"error": "incomplete mission"})
		return
	}
	mission, err := s.store.UpdateMissionDraft(request.PathValue("missionID"), input)
	if errors.Is(err, ErrMissionNotFound) {
		writeJSON(writer, http.StatusNotFound, map[string]string{"error": "mission not found"})
		return
	}
	if err != nil {
		writeError(writer, err)
		return
	}
	writeJSON(writer, http.StatusOK, mission)
}

func (s *Server) listMissionEvents(writer http.ResponseWriter, request *http.Request) {
	missionID := request.PathValue("missionID")
	if _, err := s.store.GetMissionDraft(missionID); errors.Is(err, ErrMissionNotFound) {
		writeJSON(writer, http.StatusNotFound, map[string]string{"error": "mission not found"})
		return
	} else if err != nil {
		writeError(writer, err)
		return
	}
	events, err := s.store.ListMissionEvents(missionID)
	if err != nil {
		writeError(writer, err)
		return
	}
	writeJSON(writer, http.StatusOK, events)
}

func writeError(writer http.ResponseWriter, err error) {
	if errors.Is(err, io.EOF) {
		writeJSON(writer, http.StatusBadRequest, map[string]string{"error": "invalid request"})
		return
	}
	writeJSON(writer, http.StatusInternalServerError, map[string]string{"error": "kernel request failed"})
}

func writeJSON(writer http.ResponseWriter, status int, value any) {
	writer.Header().Set("Content-Type", "application/json; charset=utf-8")
	writer.WriteHeader(status)
	_ = json.NewEncoder(writer).Encode(value)
}
