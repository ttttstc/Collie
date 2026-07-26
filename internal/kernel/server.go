package kernel

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"sync"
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
	Settings           Settings                    `json:"settings"`
	Kernel             KernelInfo                  `json:"kernel"`
	Missions           []MissionDraft              `json:"missions"`
	RuntimeProfiles    []RuntimeProfile            `json:"runtime_profiles"`
	ExecutionResources []ExecutionResource         `json:"execution_resources"`
	PlanStates         map[string]PlanState        `json:"plan_states"`
	ExecutionStates    map[string]ExecutionState   `json:"execution_states"`
	AcceptanceStates   map[string]AcceptanceState  `json:"acceptance_states"`
	ChangeStates       map[string]ChangeState      `json:"change_states"`
	CompletionReports  map[string]CompletionReport `json:"completion_reports"`
	DemoScenarios      []DemoScenario              `json:"demo_scenarios"`
}

// Server exposes the Kernel's local HTTP interface.
type Server struct {
	store         *Store
	shutdown      func()
	advisor       AdvisorGenerator
	taskExecutor  TaskExecutor
	multiCA       MultiCAProvider
	github        GitHubConnector
	workspaceRoot string
	runMu         sync.Mutex
	runCancels    map[string]context.CancelFunc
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

// WithTaskExecutor registers direct CLI execution and its workspace root.
func WithTaskExecutor(executor TaskExecutor, workspaceRoot string) Option {
	return func(server *Server) {
		server.taskExecutor = executor
		server.workspaceRoot = workspaceRoot
	}
}

// WithMultiCAProvider registers the external MultiCA boundary.
func WithMultiCAProvider(provider MultiCAProvider) Option {
	return func(server *Server) {
		server.multiCA = provider
	}
}

// WithGitHubConnector registers the GitHub/CI evidence boundary.
func WithGitHubConnector(connector GitHubConnector) Option {
	return func(server *Server) {
		server.github = connector
	}
}

// NewServer creates the local Kernel HTTP server.
func NewServer(store *Store, options ...Option) *Server {
	server := &Server{
		store:      store,
		github:     NewGitHubConnector("", nil),
		runCancels: make(map[string]context.CancelFunc),
	}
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
	mux.HandleFunc("GET /api/execution-resources", s.listExecutionResources)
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
	mux.HandleFunc("POST /api/tasks/{taskID}/runs", s.startTaskRun)
	mux.HandleFunc("GET /api/tasks/{taskID}/workpad", s.getExecutionWorkpad)
	mux.HandleFunc("PUT /api/tasks/{taskID}/workpad", s.updateExecutionWorkpad)
	mux.HandleFunc("POST /api/runs/{runID}/cancel", s.cancelRun)
	mux.HandleFunc("POST /api/runs/{runID}/input", s.supplementRun)
	mux.HandleFunc("POST /api/runs/{runID}/recover", s.recoverRun)
	mux.HandleFunc(
		"GET /api/missions/{missionID}/execution-state",
		s.getExecutionState,
	)
	mux.HandleFunc("GET /api/missions/{missionID}/acceptance-state", s.getAcceptanceState)
	mux.HandleFunc("POST /api/missions/{missionID}/evidence", s.addEvidence)
	mux.HandleFunc("POST /api/missions/{missionID}/github-evidence", s.importGitHubEvidence)
	mux.HandleFunc("POST /api/gates/{gateID}/decisions", s.decideGate)
	mux.HandleFunc(
		"POST /api/missions/{missionID}/change-proposals/generate",
		s.generateChangeProposal,
	)
	mux.HandleFunc("GET /api/missions/{missionID}/change-state", s.getChangeState)
	mux.HandleFunc(
		"POST /api/change-proposals/{proposalID}/decisions",
		s.decideChangeProposal,
	)
	mux.HandleFunc("POST /api/demo/bootstrap", s.loadDemoScenario)
	mux.HandleFunc("DELETE /api/demo/bootstrap", s.resetDemoScenario)
	mux.HandleFunc(
		"POST /api/demo/{missionID}/run",
		s.runDemoScenario,
	)
	return mux
}

func (s *Server) health(writer http.ResponseWriter, _ *http.Request) {
	writeJSON(writer, http.StatusOK, Health{Status: "running", Version: "dev"})
}

func (s *Server) bootstrap(writer http.ResponseWriter, request *http.Request) {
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
	executionResources, _ := s.executionResources(request.Context())
	planStates := make(map[string]PlanState, len(missions))
	executionStates := make(map[string]ExecutionState, len(missions))
	acceptanceStates := make(map[string]AcceptanceState, len(missions))
	changeStates := make(map[string]ChangeState, len(missions))
	completionReports := make(map[string]CompletionReport, len(missions))
	for _, mission := range missions {
		state, err := s.store.GetPlanState(mission.ID)
		if err != nil {
			writeError(writer, err)
			return
		}
		planStates[mission.ID] = state
		executionState, err := s.store.GetExecutionState(mission.ID)
		if err != nil {
			writeError(writer, err)
			return
		}
		executionStates[mission.ID] = executionState
		acceptanceState, err := s.store.GetAcceptanceState(mission.ID)
		if err != nil {
			writeError(writer, err)
			return
		}
		acceptanceStates[mission.ID] = acceptanceState
		changeState, err := s.store.GetChangeState(mission.ID)
		if err != nil {
			writeError(writer, err)
			return
		}
		changeStates[mission.ID] = changeState
		report, err := s.store.GetCompletionReport(mission.ID)
		if err != nil {
			writeError(writer, err)
			return
		}
		if report != nil {
			completionReports[mission.ID] = *report
		}
	}
	demoScenarios, err := s.store.ListDemoScenarios()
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
		Missions:           missions,
		RuntimeProfiles:    runtimeProfiles,
		ExecutionResources: executionResources,
		PlanStates:         planStates,
		ExecutionStates:    executionStates,
		AcceptanceStates:   acceptanceStates,
		ChangeStates:       changeStates,
		CompletionReports:  completionReports,
		DemoScenarios:      demoScenarios,
	})
}

func (s *Server) loadDemoScenario(writer http.ResponseWriter, _ *http.Request) {
	scenario, err := s.store.LoadDemoScenario()
	if err != nil {
		writeError(writer, err)
		return
	}
	writeJSON(writer, http.StatusCreated, scenario)
}

func (s *Server) resetDemoScenario(writer http.ResponseWriter, _ *http.Request) {
	if err := s.store.ResetDemoScenario(); err != nil {
		writeError(writer, err)
		return
	}
	writer.WriteHeader(http.StatusNoContent)
}

func (s *Server) runDemoScenario(writer http.ResponseWriter, request *http.Request) {
	scenario, err := s.store.RunDemoScenario(request.PathValue("missionID"))
	if err != nil {
		writeJSON(writer, http.StatusBadRequest, map[string]string{"error": err.Error()})
		return
	}
	writeJSON(writer, http.StatusOK, scenario)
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

func (s *Server) multiCAConfig() (MultiCAConfig, error) {
	settings, err := s.store.Settings()
	if err != nil {
		return MultiCAConfig{}, err
	}
	if settings.MultiCAMockEnabled {
		return MultiCAConfig{
			BaseURL: "mock://local", WorkspaceSlug: "demo", Language: settings.Language,
		}, nil
	}
	if settings.MultiCABaseURL == "" || settings.MultiCAWorkspaceSlug == "" {
		return MultiCAConfig{}, errors.New("MultiCA connection is incomplete")
	}
	token := ""
	if settings.MultiCATokenEnv != "" {
		token = os.Getenv(settings.MultiCATokenEnv)
	}
	return MultiCAConfig{
		BaseURL: settings.MultiCABaseURL, WorkspaceSlug: settings.MultiCAWorkspaceSlug,
		Token: token, Language: settings.Language,
	}, nil
}

func (s *Server) executionResources(ctx context.Context) ([]ExecutionResource, error) {
	if s.multiCA == nil {
		return []ExecutionResource{}, nil
	}
	config, err := s.multiCAConfig()
	if err != nil {
		return []ExecutionResource{}, nil
	}
	return s.multiCA.Discover(ctx, config)
}

func (s *Server) listExecutionResources(writer http.ResponseWriter, request *http.Request) {
	resources, err := s.executionResources(request.Context())
	if err != nil {
		writeJSON(writer, http.StatusBadGateway, map[string]string{"error": "MultiCA resources are unavailable"})
		return
	}
	writeJSON(writer, http.StatusOK, resources)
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

func (s *Server) startTaskRun(writer http.ResponseWriter, request *http.Request) {
	var input struct {
		ExecutorType  string `json:"executor_type"`
		ExecutorID    string `json:"executor_id"`
		RuntimeID     string `json:"runtime_id"`
		Model         string `json:"model"`
		ThinkingLevel string `json:"thinking_level"`
	}
	decoder := json.NewDecoder(io.LimitReader(request.Body, 64<<10))
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(&input); err != nil {
		writeJSON(writer, http.StatusBadRequest, map[string]string{"error": "executor selection is invalid"})
		return
	}
	if input.ExecutorType == "" {
		input.ExecutorType = "local_cli"
	}
	if input.ExecutorType == "local_cli" && input.RuntimeID == "" {
		writeJSON(writer, http.StatusBadRequest, map[string]string{"error": "runtime profile is required"})
		return
	}
	if input.ExecutorType == "local_cli" && (s.taskExecutor == nil || s.workspaceRoot == "") {
		writeJSON(writer, http.StatusServiceUnavailable, map[string]string{"error": "task executor is not configured"})
		return
	}
	if input.ExecutorType == "local_cli" {
		if _, err := s.store.RuntimeProfile(input.RuntimeID); err != nil {
			writeJSON(writer, http.StatusBadRequest, map[string]string{"error": "runtime profile was not found"})
			return
		}
	} else if input.ExecutorType != "multica_agent" && input.ExecutorType != "multica_squad" {
		writeJSON(writer, http.StatusBadRequest, map[string]string{"error": "executor type is unsupported"})
		return
	} else if s.multiCA == nil || input.ExecutorID == "" {
		writeJSON(writer, http.StatusServiceUnavailable, map[string]string{"error": "MultiCA executor is not configured"})
		return
	}
	selectedResource := ExecutionResource{}
	if input.ExecutorType != "local_cli" {
		resources, err := s.executionResources(request.Context())
		if err != nil {
			writeJSON(writer, http.StatusBadGateway, map[string]string{"error": "MultiCA resources are unavailable"})
			return
		}
		found := false
		for _, resource := range resources {
			if resource.ID == input.ExecutorID &&
				resource.Type == input.ExecutorType &&
				resource.Available {
				found = true
				selectedResource = resource
			}
		}
		if !found {
			writeJSON(writer, http.StatusBadRequest, map[string]string{"error": "MultiCA executor was not found"})
			return
		}
	}
	task, err := s.store.GetTask(request.PathValue("taskID"))
	if err != nil {
		writeJSON(writer, http.StatusConflict, map[string]string{"error": "task is not ready"})
		return
	}
	mission, err := s.store.GetMissionDraft(task.MissionID)
	if err != nil {
		writeError(writer, err)
		return
	}
	planState, err := s.store.GetPlanState(task.MissionID)
	if err != nil || planState.CurrentVersion == nil {
		writeJSON(writer, http.StatusConflict, map[string]string{"error": "published plan is required"})
		return
	}
	settings, err := s.store.Settings()
	if err != nil {
		writeError(writer, err)
		return
	}
	workpad, err := s.store.GetExecutionWorkpad(task.ID)
	if err != nil {
		writeError(writer, err)
		return
	}
	prompt, err := PackageTaskPrompt(PromptContext{
		Mission:  mission,
		Plan:     *planState.CurrentVersion,
		Task:     task,
		Workpad:  workpad,
		Language: settings.Language,
	})
	if err != nil {
		writeJSON(writer, http.StatusUnprocessableEntity, map[string]string{"error": err.Error()})
		return
	}
	var run RunRecord
	workspace := ""
	if input.ExecutorType == "local_cli" {
		workspace = filepath.Join(s.workspaceRoot, task.MissionID, task.ID)
		if err := os.MkdirAll(workspace, 0o755); err != nil {
			writeError(writer, err)
			return
		}
		run, err = s.store.StartRunWithOptions(
			task,
			input.RuntimeID,
			workspace,
			input.Model,
			input.ThinkingLevel,
		)
	} else {
		run, err = s.store.StartExternalRun(
			task,
			input.ExecutorType,
			input.ExecutorID,
			settings.Language,
		)
	}
	if errors.Is(err, ErrTaskNotReady) {
		writeJSON(writer, http.StatusConflict, map[string]string{"error": "task is not ready"})
		return
	}
	if err != nil {
		writeError(writer, err)
		return
	}
	executionRequest := TaskExecutionRequest{
		Mission:       mission,
		Plan:          *planState.CurrentVersion,
		Task:          task,
		RuntimeID:     input.RuntimeID,
		Model:         input.Model,
		ThinkingLevel: input.ThinkingLevel,
		Prompt:        prompt,
		Workspace:     workspace,
	}
	if input.ExecutorType == "local_cli" {
		s.launchRun(run, executionRequest)
	} else {
		s.launchMultiCARun(
			run,
			executionRequest,
			selectedResource,
		)
	}
	writeJSON(writer, http.StatusAccepted, run)
}

func (s *Server) recoverRun(writer http.ResponseWriter, request *http.Request) {
	var input struct {
		Mode      string `json:"mode"`
		UserInput string `json:"user_input"`
	}
	decoder := json.NewDecoder(io.LimitReader(request.Body, 64<<10))
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(&input); err != nil ||
		(input.Mode != "resume" && input.Mode != "new") {
		writeJSON(writer, http.StatusBadRequest, map[string]string{"error": "recovery mode is invalid"})
		return
	}
	priorExecutorType, _, _, err := s.store.GetRunExternalReference(request.PathValue("runID"))
	if err != nil {
		writeJSON(writer, http.StatusConflict, map[string]string{"error": "run cannot be recovered"})
		return
	}
	if priorExecutorType == "local_cli" && s.taskExecutor == nil {
		writeJSON(writer, http.StatusServiceUnavailable, map[string]string{"error": "task executor is not configured"})
		return
	}
	if priorExecutorType != "local_cli" && s.multiCA == nil {
		writeJSON(writer, http.StatusServiceUnavailable, map[string]string{"error": "MultiCA executor is not configured"})
		return
	}
	if priorExecutorType != "local_cli" && input.Mode == "resume" {
		writeJSON(writer, http.StatusBadRequest, map[string]string{"error": "MultiCA recovery requires a new Run"})
		return
	}
	run, recovery, err := s.store.StartRecoveryRun(
		request.PathValue("runID"),
		input.Mode == "resume",
	)
	if errors.Is(err, ErrTaskNotReady) {
		writeJSON(writer, http.StatusConflict, map[string]string{"error": "run cannot be recovered"})
		return
	}
	if err != nil {
		writeError(writer, err)
		return
	}
	s.runMu.Lock()
	cancelPrior := s.runCancels[request.PathValue("runID")]
	s.runMu.Unlock()
	if cancelPrior != nil {
		cancelPrior()
	}
	task, err := s.store.GetTask(run.TaskID)
	if err != nil {
		writeError(writer, err)
		return
	}
	mission, err := s.store.GetMissionDraft(run.MissionID)
	if err != nil {
		writeError(writer, err)
		return
	}
	planState, err := s.store.GetPlanState(run.MissionID)
	if err != nil || planState.CurrentVersion == nil {
		writeJSON(writer, http.StatusConflict, map[string]string{"error": "published plan is required"})
		return
	}
	settings, err := s.store.Settings()
	if err != nil {
		writeError(writer, err)
		return
	}
	workpad, err := s.store.GetExecutionWorkpad(task.ID)
	if err != nil {
		writeError(writer, err)
		return
	}
	prompt, err := PackageTaskPrompt(PromptContext{
		Mission: mission, Plan: *planState.CurrentVersion, Task: task,
		Workpad: workpad, Language: settings.Language,
	})
	if err != nil {
		writeJSON(writer, http.StatusUnprocessableEntity, map[string]string{"error": err.Error()})
		return
	}
	if input.UserInput != "" {
		prompt += "\n\n用户补充输入：\n" + input.UserInput
	}
	executionRequest := TaskExecutionRequest{
		Mission:         mission,
		Plan:            *planState.CurrentVersion,
		Task:            task,
		RuntimeID:       recovery.RuntimeID,
		Model:           recovery.Model,
		ThinkingLevel:   recovery.ThinkingLevel,
		Prompt:          prompt,
		Workspace:       recovery.Workspace,
		ResumeSessionID: recovery.ResumeSessionID,
	}
	if recovery.ExecutorType == "local_cli" {
		s.launchRun(run, executionRequest)
	} else {
		s.launchMultiCARun(
			run,
			executionRequest,
			ExecutionResource{
				ID: recovery.ExecutorID, Type: recovery.ExecutorType, Available: true,
			},
		)
	}
	writeJSON(writer, http.StatusAccepted, run)
}

func (s *Server) getExecutionWorkpad(writer http.ResponseWriter, request *http.Request) {
	workpad, err := s.store.GetExecutionWorkpad(request.PathValue("taskID"))
	if errors.Is(err, ErrTaskNotReady) {
		writeJSON(writer, http.StatusNotFound, map[string]string{"error": "task workpad was not found"})
		return
	}
	if err != nil {
		writeError(writer, err)
		return
	}
	writeJSON(writer, http.StatusOK, workpad)
}

func (s *Server) updateExecutionWorkpad(writer http.ResponseWriter, request *http.Request) {
	var input ExecutionWorkpadInput
	decoder := json.NewDecoder(io.LimitReader(request.Body, 256<<10))
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(&input); err != nil {
		writeJSON(writer, http.StatusBadRequest, map[string]string{"error": "invalid workpad"})
		return
	}
	workpad, err := s.store.updateExecutionWorkpad(request.PathValue("taskID"), input)
	if errors.Is(err, ErrTaskNotReady) {
		writeJSON(writer, http.StatusNotFound, map[string]string{"error": "task workpad was not found"})
		return
	}
	if err != nil {
		writeError(writer, err)
		return
	}
	writeJSON(writer, http.StatusOK, workpad)
}

func (s *Server) cancelRun(writer http.ResponseWriter, request *http.Request) {
	runID := request.PathValue("runID")
	if err := s.store.CancelRun(runID); err != nil {
		writeError(writer, err)
		return
	}
	s.runMu.Lock()
	cancel := s.runCancels[runID]
	s.runMu.Unlock()
	if cancel != nil {
		cancel()
	}
	writeJSON(writer, http.StatusAccepted, map[string]string{"status": "cancelled"})
}

func (s *Server) supplementRun(writer http.ResponseWriter, request *http.Request) {
	if s.multiCA == nil {
		writeJSON(writer, http.StatusServiceUnavailable, map[string]string{"error": "MultiCA executor is not configured"})
		return
	}
	var input struct {
		Content string `json:"content"`
	}
	decoder := json.NewDecoder(io.LimitReader(request.Body, 64<<10))
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(&input); err != nil || input.Content == "" {
		writeJSON(writer, http.StatusBadRequest, map[string]string{"error": "input content is required"})
		return
	}
	executorType, _, issueID, err := s.store.GetRunExternalReference(request.PathValue("runID"))
	if err != nil ||
		(executorType != "multica_agent" && executorType != "multica_squad") ||
		issueID == "" {
		writeJSON(writer, http.StatusConflict, map[string]string{"error": "run has no active MultiCA issue"})
		return
	}
	config, err := s.multiCAConfig()
	if err != nil {
		writeJSON(writer, http.StatusServiceUnavailable, map[string]string{"error": "MultiCA connection is incomplete"})
		return
	}
	if err := s.multiCA.Supplement(request.Context(), config, issueID, input.Content); err != nil {
		writeJSON(writer, http.StatusBadGateway, map[string]string{"error": "MultiCA input was rejected"})
		return
	}
	writeJSON(writer, http.StatusAccepted, map[string]string{"status": "accepted"})
}

func (s *Server) launchRun(run RunRecord, executionRequest TaskExecutionRequest) {
	executionContext, cancel := context.WithCancel(context.Background())
	s.runMu.Lock()
	s.runCancels[run.ID] = cancel
	s.runMu.Unlock()
	go func() {
		defer func() {
			cancel()
			s.runMu.Lock()
			delete(s.runCancels, run.ID)
			s.runMu.Unlock()
		}()
		result, executeErr := s.taskExecutor.Execute(
			executionContext,
			executionRequest,
			func(observation RunObservation) {
				_ = s.store.RecordRunObservation(run.ID, observation)
			},
		)
		if errors.Is(executeErr, context.Canceled) {
			result.Status = "cancelled"
			executeErr = nil
		}
		_ = s.store.FinishRun(run, result, executeErr)
	}()
}

func (s *Server) launchMultiCARun(
	run RunRecord,
	executionRequest TaskExecutionRequest,
	resource ExecutionResource,
) {
	executionContext, cancel := context.WithCancel(context.Background())
	s.runMu.Lock()
	s.runCancels[run.ID] = cancel
	s.runMu.Unlock()
	go func() {
		defer func() {
			cancel()
			s.runMu.Lock()
			delete(s.runCancels, run.ID)
			s.runMu.Unlock()
		}()
		config, configErr := s.multiCAConfig()
		if configErr != nil {
			_ = s.store.FinishRun(run, TaskExecutionResult{}, configErr)
			return
		}
		result, executeErr := s.multiCA.Execute(
			executionContext,
			config,
			executionRequest,
			resource,
			func(observation RunObservation) {
				_ = s.store.RecordRunObservation(run.ID, observation)
			},
		)
		if errors.Is(executeErr, context.Canceled) {
			result.Status = "cancelled"
			executeErr = nil
		}
		_ = s.store.FinishRun(run, result, executeErr)
	}()
}

func (s *Server) getExecutionState(writer http.ResponseWriter, request *http.Request) {
	state, err := s.store.GetExecutionState(request.PathValue("missionID"))
	if err != nil {
		writeError(writer, err)
		return
	}
	writeJSON(writer, http.StatusOK, state)
}

func (s *Server) getAcceptanceState(writer http.ResponseWriter, request *http.Request) {
	state, err := s.store.GetAcceptanceState(request.PathValue("missionID"))
	if err != nil {
		writeError(writer, err)
		return
	}
	writeJSON(writer, http.StatusOK, state)
}

func (s *Server) addEvidence(writer http.ResponseWriter, request *http.Request) {
	var input EvidenceInput
	decoder := json.NewDecoder(io.LimitReader(request.Body, 256<<10))
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(&input); err != nil {
		writeJSON(writer, http.StatusBadRequest, map[string]string{"error": "invalid evidence"})
		return
	}
	input.MissionID = request.PathValue("missionID")
	evidence, err := s.store.AddEvidence(input)
	if err != nil {
		writeJSON(writer, http.StatusUnprocessableEntity, map[string]string{"error": err.Error()})
		return
	}
	writeJSON(writer, http.StatusCreated, evidence)
}

func (s *Server) importGitHubEvidence(writer http.ResponseWriter, request *http.Request) {
	var input struct {
		TaskID         string `json:"task_id"`
		RunID          string `json:"run_id"`
		RequirementID  string `json:"requirement_id"`
		PullRequestURL string `json:"pull_request_url"`
	}
	decoder := json.NewDecoder(io.LimitReader(request.Body, 64<<10))
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(&input); err != nil || input.TaskID == "" ||
		input.RequirementID == "" || input.PullRequestURL == "" {
		writeJSON(writer, http.StatusBadRequest, map[string]string{"error": "GitHub evidence request is invalid"})
		return
	}
	drafts, err := s.github.Collect(
		request.Context(), input.PullRequestURL, os.Getenv("GITHUB_TOKEN"))
	if err != nil {
		writeJSON(writer, http.StatusBadGateway, map[string]string{"error": err.Error()})
		return
	}
	evidence := make([]EvidenceReference, 0, len(drafts))
	for _, draft := range drafts {
		item, err := s.store.AddEvidence(EvidenceInput{
			MissionID: request.PathValue("missionID"), TaskID: input.TaskID,
			RunID: input.RunID, RequirementID: input.RequirementID,
			SourceType: draft.SourceType, ExternalURI: draft.ExternalURI,
			ExternalRef: draft.ExternalRef, Summary: draft.Summary,
			ValidationStatus: draft.ValidationStatus, Snapshot: draft.Snapshot,
		})
		if err != nil {
			writeJSON(writer, http.StatusUnprocessableEntity, map[string]string{"error": err.Error()})
			return
		}
		evidence = append(evidence, item)
	}
	writeJSON(writer, http.StatusCreated, evidence)
}

func (s *Server) decideGate(writer http.ResponseWriter, request *http.Request) {
	var input GateDecisionInput
	decoder := json.NewDecoder(io.LimitReader(request.Body, 64<<10))
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(&input); err != nil {
		writeJSON(writer, http.StatusBadRequest, map[string]string{"error": "invalid gate decision"})
		return
	}
	decision, err := s.store.DecideGate(request.PathValue("gateID"), input)
	if err != nil {
		writeJSON(writer, http.StatusConflict, map[string]string{"error": err.Error()})
		return
	}
	writeJSON(writer, http.StatusCreated, decision)
}

func (s *Server) generateChangeProposal(writer http.ResponseWriter, request *http.Request) {
	if s.advisor == nil {
		writeJSON(writer, http.StatusServiceUnavailable, map[string]string{"error": "advisor is not configured"})
		return
	}
	var input struct {
		Reason    string `json:"reason"`
		RuntimeID string `json:"runtime_id"`
	}
	decoder := json.NewDecoder(io.LimitReader(request.Body, 64<<10))
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(&input); err != nil || input.Reason == "" {
		writeJSON(writer, http.StatusBadRequest, map[string]string{"error": "change reason is required"})
		return
	}
	settings, err := s.store.Settings()
	if err != nil {
		writeError(writer, err)
		return
	}
	if input.RuntimeID == "" {
		input.RuntimeID = settings.DefaultAdvisorRuntimeID
	}
	mission, err := s.store.GetMissionDraft(request.PathValue("missionID"))
	if err != nil {
		writeError(writer, err)
		return
	}
	planState, err := s.store.GetPlanState(mission.ID)
	if err != nil || planState.CurrentVersion == nil {
		writeJSON(writer, http.StatusConflict, map[string]string{"error": "published plan is required"})
		return
	}
	tasks, err := s.store.ListTasks(mission.ID)
	if err != nil {
		writeError(writer, err)
		return
	}
	evidence, err := s.store.listEvidence(mission.ID)
	if err != nil {
		writeError(writer, err)
		return
	}
	raw, err := s.advisor.Generate(request.Context(), AdvisorRequest{
		Mission: mission, RuntimeID: input.RuntimeID,
		Prompt: buildChangeAdvisorPrompt(
			mission, *planState.CurrentVersion, tasks, evidence, input.Reason,
		),
	})
	if err != nil {
		writeJSON(writer, http.StatusBadGateway, map[string]string{"error": "advisor change proposal failed"})
		return
	}
	document, err := ParseChangeProposal(
		raw, mission, *planState.CurrentVersion, tasks, evidence,
	)
	if err != nil {
		writeJSON(writer, http.StatusUnprocessableEntity, map[string]string{"error": err.Error()})
		return
	}
	proposal, err := s.store.SaveChangeProposal(
		mission.ID, input.RuntimeID, input.Reason, document,
	)
	if err != nil {
		writeJSON(writer, http.StatusUnprocessableEntity, map[string]string{"error": err.Error()})
		return
	}
	writeJSON(writer, http.StatusCreated, proposal)
}

func (s *Server) getChangeState(writer http.ResponseWriter, request *http.Request) {
	state, err := s.store.GetChangeState(request.PathValue("missionID"))
	if err != nil {
		writeError(writer, err)
		return
	}
	writeJSON(writer, http.StatusOK, state)
}

func (s *Server) decideChangeProposal(writer http.ResponseWriter, request *http.Request) {
	var input struct {
		Decision string `json:"decision"`
		Actor    string `json:"actor"`
	}
	decoder := json.NewDecoder(io.LimitReader(request.Body, 64<<10))
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(&input); err != nil {
		writeJSON(writer, http.StatusBadRequest, map[string]string{"error": "invalid change decision"})
		return
	}
	version, err := s.store.DecideChangeProposal(
		request.PathValue("proposalID"), input.Decision, input.Actor,
	)
	if err != nil {
		writeJSON(writer, http.StatusConflict, map[string]string{"error": err.Error()})
		return
	}
	if input.Decision == "rejected" {
		writeJSON(writer, http.StatusOK, map[string]string{"status": "rejected"})
		return
	}
	writeJSON(writer, http.StatusCreated, version)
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
