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
	Settings        Settings             `json:"settings"`
	Kernel          KernelInfo           `json:"kernel"`
	Missions        []MissionDraft       `json:"missions"`
	RuntimeProfiles []RuntimeProfile     `json:"runtime_profiles"`
	PlanStates      map[string]PlanState `json:"plan_states"`
}

// Server exposes the Kernel's local HTTP interface.
type Server struct {
	store    *Store
	shutdown func()
	advisor  AdvisorGenerator
}

// Option configures a Server.
type Option func(*Server)

// WithShutdown registers the process shutdown action.
func WithShutdown(shutdown func()) Option {
	return func(server *Server) {
		server.shutdown = shutdown
	}
}

// WithAdvisorGenerator registers the suggestion-only Advisor Agent seam.
func WithAdvisorGenerator(advisor AdvisorGenerator) Option {
	return func(server *Server) {
		server.advisor = advisor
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
	mux.HandleFunc(
		"POST /api/missions/{missionID}/plan-draft/generate",
		s.generatePlanDraft,
	)
	mux.HandleFunc("PUT /api/missions/{missionID}/plan-draft", s.updatePlanDraft)
	mux.HandleFunc(
		"POST /api/missions/{missionID}/plan-draft/confirm",
		s.confirmPlanDraft,
	)
	mux.HandleFunc("GET /api/missions/{missionID}/plan-state", s.getPlanState)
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
	runtimeProfiles, err := s.store.RuntimeProfiles()
	if err != nil {
		writeError(writer, err)
		return
	}
	planStates := make(map[string]PlanState, len(missions))
	for _, mission := range missions {
		state, err := s.store.GetPlanState(mission.ID)
		if err != nil {
			writeError(writer, err)
			return
		}
		planStates[mission.ID] = state
	}
	writeJSON(writer, http.StatusOK, Bootstrap{
		Settings: settings,
		Kernel: KernelInfo{
			Status:      "running",
			LaunchCount: launchCount,
		},
		Missions:        missions,
		RuntimeProfiles: runtimeProfiles,
		PlanStates:      planStates,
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
	if _, err := s.store.RuntimeProfile(settings.DefaultAdvisorRuntimeID); err != nil {
		writeJSON(writer, http.StatusBadRequest, map[string]string{"error": "default advisor runtime was not found"})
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

func (s *Server) generatePlanDraft(writer http.ResponseWriter, request *http.Request) {
	if s.advisor == nil {
		writeJSON(writer, http.StatusServiceUnavailable, map[string]string{"error": "advisor is not configured"})
		return
	}
	var input struct {
		RuntimeID string `json:"runtime_id"`
	}
	decoder := json.NewDecoder(io.LimitReader(request.Body, 64<<10))
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(&input); err != nil || input.RuntimeID == "" {
		writeJSON(writer, http.StatusBadRequest, map[string]string{"error": "runtime profile is required"})
		return
	}
	if _, err := s.store.RuntimeProfile(input.RuntimeID); errors.Is(err, ErrRuntimeProfileNotFound) {
		writeJSON(writer, http.StatusBadRequest, map[string]string{"error": "runtime profile was not found"})
		return
	} else if err != nil {
		writeError(writer, err)
		return
	}
	mission, err := s.store.GetMissionDraft(request.PathValue("missionID"))
	if errors.Is(err, ErrMissionNotFound) {
		writeJSON(writer, http.StatusNotFound, map[string]string{"error": "mission not found"})
		return
	}
	if err != nil {
		writeError(writer, err)
		return
	}
	advisorRequest := AdvisorRequest{
		Mission:   mission,
		RuntimeID: input.RuntimeID,
		Prompt:    buildAdvisorPrompt(mission),
	}
	raw, err := s.advisor.Generate(request.Context(), advisorRequest)
	if err != nil {
		writeJSON(writer, http.StatusBadGateway, map[string]string{"error": "advisor execution failed"})
		return
	}
	proposal, err := ParsePlanProposal(raw, mission)
	if err != nil {
		writeJSON(writer, http.StatusUnprocessableEntity, map[string]string{"error": err.Error()})
		return
	}
	draft, err := s.store.SavePlanDraft(mission.ID, input.RuntimeID, proposal)
	if errors.Is(err, ErrPlanAlreadyPublished) {
		writeJSON(writer, http.StatusConflict, map[string]string{"error": "plan is already published"})
		return
	}
	if err != nil {
		writeError(writer, err)
		return
	}
	writeJSON(writer, http.StatusCreated, draft)
}

func (s *Server) updatePlanDraft(writer http.ResponseWriter, request *http.Request) {
	mission, err := s.store.GetMissionDraft(request.PathValue("missionID"))
	if errors.Is(err, ErrMissionNotFound) {
		writeJSON(writer, http.StatusNotFound, map[string]string{"error": "mission not found"})
		return
	}
	if err != nil {
		writeError(writer, err)
		return
	}
	var proposal PlanProposal
	decoder := json.NewDecoder(io.LimitReader(request.Body, 512<<10))
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(&proposal); err != nil {
		writeJSON(writer, http.StatusBadRequest, map[string]string{"error": "invalid plan proposal"})
		return
	}
	if err := validatePlanProposal(proposal, mission); err != nil {
		writeJSON(writer, http.StatusUnprocessableEntity, map[string]string{"error": err.Error()})
		return
	}
	draft, err := s.store.UpdatePlanDraft(mission.ID, proposal)
	if errors.Is(err, ErrPlanAlreadyPublished) {
		writeJSON(writer, http.StatusConflict, map[string]string{"error": "plan is already published"})
		return
	}
	if errors.Is(err, ErrPlanDraftNotFound) {
		writeJSON(writer, http.StatusNotFound, map[string]string{"error": "plan draft not found"})
		return
	}
	if err != nil {
		writeError(writer, err)
		return
	}
	writeJSON(writer, http.StatusOK, draft)
}

func (s *Server) confirmPlanDraft(writer http.ResponseWriter, request *http.Request) {
	version, err := s.store.PublishFirstPlanVersion(request.PathValue("missionID"))
	if errors.Is(err, ErrPlanAlreadyPublished) {
		writeJSON(writer, http.StatusConflict, map[string]string{"error": "plan is already published"})
		return
	}
	if errors.Is(err, ErrPlanDraftNotFound) {
		writeJSON(writer, http.StatusNotFound, map[string]string{"error": "plan draft not found"})
		return
	}
	if err != nil {
		writeError(writer, err)
		return
	}
	writeJSON(writer, http.StatusCreated, version)
}

func (s *Server) getPlanState(writer http.ResponseWriter, request *http.Request) {
	if _, err := s.store.GetMissionDraft(request.PathValue("missionID")); errors.Is(err, ErrMissionNotFound) {
		writeJSON(writer, http.StatusNotFound, map[string]string{"error": "mission not found"})
		return
	} else if err != nil {
		writeError(writer, err)
		return
	}
	state, err := s.store.GetPlanState(request.PathValue("missionID"))
	if err != nil {
		writeError(writer, err)
		return
	}
	writeJSON(writer, http.StatusOK, state)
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
