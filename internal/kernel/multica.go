package kernel

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"net/url"
	"strings"
	"time"

	"github.com/gorilla/websocket"
)

// MultiCAConfig contains one external MultiCA connection. Token stays outside SQLite.
type MultiCAConfig struct {
	BaseURL       string
	WorkspaceSlug string
	Token         string
	Language      string
}

// ExecutionResource is one selectable external Agent or Squad.
type ExecutionResource struct {
	ID          string `json:"id"`
	Type        string `json:"type"`
	DisplayName string `json:"display_name"`
	Available   bool   `json:"available"`
}

// MultiCAProvider is the narrow external boundary used by the Kernel.
type MultiCAProvider interface {
	Discover(context.Context, MultiCAConfig) ([]ExecutionResource, error)
	Execute(
		context.Context,
		MultiCAConfig,
		TaskExecutionRequest,
		ExecutionResource,
		func(RunObservation),
	) (TaskExecutionResult, error)
	Supplement(context.Context, MultiCAConfig, string, string) error
	Cancel(context.Context, MultiCAConfig, string) error
}

type multiCATask struct {
	ID      string          `json:"id"`
	AgentID string          `json:"agent_id"`
	IssueID string          `json:"issue_id"`
	Status  string          `json:"status"`
	Result  json.RawMessage `json:"result"`
	Error   string          `json:"error"`
}

type multiCAEvent struct {
	Type    string          `json:"type"`
	Payload json.RawMessage `json:"payload"`
}

// MultiCAClient adapts MultiCA REST and WebSocket contracts to Collie execution.
type MultiCAClient struct {
	httpClient *http.Client
	logger     *slog.Logger
}

// NewMultiCAClient creates an external adapter without owning MultiCA runtime state.
func NewMultiCAClient(logger *slog.Logger) *MultiCAClient {
	if logger == nil {
		logger = slog.Default()
	}
	return &MultiCAClient{
		httpClient: &http.Client{Timeout: 15 * time.Second},
		logger:     logger,
	}
}

// Discover lists active Agents first, then active Squads.
func (client *MultiCAClient) Discover(
	ctx context.Context,
	config MultiCAConfig,
) ([]ExecutionResource, error) {
	if config.BaseURL == "mock://local" {
		agentName, squadName := "演示智能体", "演示小队"
		if config.Language == "en" {
			agentName, squadName = "Demo Agent", "Demo Squad"
		}
		return []ExecutionResource{
			{
				ID: "mock-agent", Type: "multica_agent",
				DisplayName: agentName, Available: true,
			},
			{
				ID: "mock-squad", Type: "multica_squad",
				DisplayName: squadName, Available: true,
			},
		}, nil
	}
	var agents []struct {
		ID         string  `json:"id"`
		Name       string  `json:"name"`
		ArchivedAt *string `json:"archived_at"`
	}
	if err := client.getJSON(ctx, config, "/api/agents", &agents); err != nil {
		return nil, fmt.Errorf("list MultiCA agents: %w", err)
	}
	var squads []struct {
		ID         string  `json:"id"`
		Name       string  `json:"name"`
		ArchivedAt *string `json:"archived_at"`
	}
	if err := client.getJSON(ctx, config, "/api/squads", &squads); err != nil {
		return nil, fmt.Errorf("list MultiCA squads: %w", err)
	}
	resources := make([]ExecutionResource, 0, len(agents)+len(squads))
	for _, agent := range agents {
		if agent.ArchivedAt == nil {
			resources = append(resources, ExecutionResource{
				ID: agent.ID, Type: "multica_agent", DisplayName: agent.Name, Available: true,
			})
		}
	}
	for _, squad := range squads {
		if squad.ArchivedAt == nil {
			resources = append(resources, ExecutionResource{
				ID: squad.ID, Type: "multica_squad", DisplayName: squad.Name, Available: true,
			})
		}
	}
	return resources, nil
}

// Execute submits one prompt, consumes realtime events, then falls back to snapshots.
func (client *MultiCAClient) Execute(
	ctx context.Context,
	config MultiCAConfig,
	request TaskExecutionRequest,
	resource ExecutionResource,
	observe func(RunObservation),
) (TaskExecutionResult, error) {
	if config.BaseURL == "mock://local" {
		return executeMockMultiCA(ctx, config, request, resource, observe)
	}
	body := map[string]any{"prompt": request.Prompt}
	switch resource.Type {
	case "multica_agent":
		body["agent_id"] = resource.ID
	case "multica_squad":
		body["squad_id"] = resource.ID
	default:
		return TaskExecutionResult{}, errors.New("unsupported MultiCA executor type")
	}
	var submission struct {
		TaskID string `json:"task_id"`
	}
	if err := client.sendJSON(ctx, config, http.MethodPost, "/api/issues/quick-create", body, &submission); err != nil {
		return TaskExecutionResult{}, fmt.Errorf("submit MultiCA task: %w", err)
	}
	if submission.TaskID == "" {
		return TaskExecutionResult{}, errors.New("MultiCA submission omitted task id")
	}
	observe(RunObservation{
		Status: "submitted",
		ProgressSummary: localized(
			config.Language,
			"MultiCA 已接收任务",
			"MultiCA accepted the Task",
		),
		SessionID:      submission.TaskID,
		ExternalTaskID: submission.TaskID,
	})

	task, realtimeErr := client.observeRealtime(ctx, config, submission.TaskID, observe)
	if realtimeErr == nil && isMultiCATerminal(task.Status) {
		return multiCATaskResult(task), nil
	}
	if realtimeErr != nil && !errors.Is(realtimeErr, context.Canceled) {
		client.logger.Debug("MultiCA realtime disconnected; switching to snapshots", "error", realtimeErr)
	}
	for {
		task, err := client.snapshot(ctx, config, submission.TaskID)
		if err == nil {
			observeMultiCATask(task, config.Language, observe)
			if isMultiCATerminal(task.Status) {
				return multiCATaskResult(task), nil
			}
		} else if ctx.Err() == nil {
			client.logger.Debug("MultiCA snapshot failed", "error", err)
		}
		select {
		case <-ctx.Done():
			cancelCtx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
			defer cancel()
			_ = client.Cancel(cancelCtx, config, submission.TaskID)
			return TaskExecutionResult{
				Status: "cancelled", SessionID: submission.TaskID,
			}, ctx.Err()
		case <-time.After(500 * time.Millisecond):
		}
	}
}

func (client *MultiCAClient) observeRealtime(
	ctx context.Context,
	config MultiCAConfig,
	taskID string,
	observe func(RunObservation),
) (multiCATask, error) {
	websocketURL, err := url.Parse(strings.TrimRight(config.BaseURL, "/"))
	if err != nil {
		return multiCATask{}, err
	}
	switch websocketURL.Scheme {
	case "http":
		websocketURL.Scheme = "ws"
	case "https":
		websocketURL.Scheme = "wss"
	default:
		return multiCATask{}, errors.New("MultiCA URL must use http or https")
	}
	websocketURL.Path = strings.TrimRight(websocketURL.Path, "/") + "/ws"
	query := websocketURL.Query()
	query.Set("workspace_slug", config.WorkspaceSlug)
	websocketURL.RawQuery = query.Encode()
	connection, _, err := websocket.DefaultDialer.DialContext(ctx, websocketURL.String(), nil)
	if err != nil {
		return multiCATask{}, err
	}
	defer connection.Close()
	if config.Token != "" {
		if err := connection.WriteJSON(map[string]any{
			"type": "auth", "payload": map[string]string{"token": config.Token},
		}); err != nil {
			return multiCATask{}, err
		}
	}
	stop := make(chan struct{})
	defer close(stop)
	go func() {
		select {
		case <-ctx.Done():
			_ = connection.Close()
		case <-stop:
		}
	}()
	for {
		var event multiCAEvent
		if err := connection.ReadJSON(&event); err != nil {
			return multiCATask{}, err
		}
		if event.Type == "auth_ack" || !strings.HasPrefix(event.Type, "task:") {
			continue
		}
		if event.Type == "task:message" || event.Type == "task:progress" {
			var payload struct {
				TaskID  string `json:"task_id"`
				IssueID string `json:"issue_id"`
				Content string `json:"content"`
				Output  string `json:"output"`
			}
			if json.Unmarshal(event.Payload, &payload) != nil || payload.TaskID != taskID {
				continue
			}
			activity := payload.Content
			if activity == "" {
				activity = payload.Output
			}
			observe(RunObservation{
				Status: "running",
				ProgressSummary: localized(
					config.Language,
					"MultiCA 正在执行任务",
					"MultiCA is executing the Task",
				),
				CurrentActivity: activity, SessionID: taskID,
				ExternalTaskID: taskID, ExternalIssueID: payload.IssueID,
			})
			continue
		}
		var task multiCATask
		if err := json.Unmarshal(event.Payload, &task); err != nil || task.ID != taskID {
			var payload struct {
				TaskID  string `json:"task_id"`
				AgentID string `json:"agent_id"`
				IssueID string `json:"issue_id"`
				Status  string `json:"status"`
			}
			if json.Unmarshal(event.Payload, &payload) != nil || payload.TaskID != taskID {
				continue
			}
			task = multiCATask{
				ID: payload.TaskID, AgentID: payload.AgentID,
				IssueID: payload.IssueID, Status: payload.Status,
			}
		}
		if task.Status == "" {
			task.Status = strings.TrimPrefix(event.Type, "task:")
		}
		observeMultiCATask(task, config.Language, observe)
		if isMultiCATerminal(task.Status) {
			return client.snapshot(ctx, config, taskID)
		}
	}
}

func (client *MultiCAClient) snapshot(
	ctx context.Context,
	config MultiCAConfig,
	taskID string,
) (multiCATask, error) {
	var tasks []multiCATask
	if err := client.getJSON(ctx, config, "/api/agent-task-snapshot", &tasks); err != nil {
		return multiCATask{}, err
	}
	for _, task := range tasks {
		if task.ID == taskID {
			return task, nil
		}
	}
	return multiCATask{}, errors.New("MultiCA task not present in snapshot")
}

// Supplement posts user input to the backing MultiCA Issue.
func (client *MultiCAClient) Supplement(
	ctx context.Context,
	config MultiCAConfig,
	issueID string,
	content string,
) error {
	if config.BaseURL == "mock://local" {
		return nil
	}
	return client.sendJSON(
		ctx,
		config,
		http.MethodPost,
		"/api/issues/"+url.PathEscape(issueID)+"/comments",
		map[string]any{"content": content, "type": "comment"},
		nil,
	)
}

// Cancel asks MultiCA to cancel its Agent Task.
func (client *MultiCAClient) Cancel(
	ctx context.Context,
	config MultiCAConfig,
	taskID string,
) error {
	if config.BaseURL == "mock://local" {
		return nil
	}
	return client.sendJSON(
		ctx,
		config,
		http.MethodPost,
		"/api/tasks/"+url.PathEscape(taskID)+"/cancel",
		nil,
		nil,
	)
}

func executeMockMultiCA(
	ctx context.Context,
	config MultiCAConfig,
	request TaskExecutionRequest,
	resource ExecutionResource,
	observe func(RunObservation),
) (TaskExecutionResult, error) {
	externalTaskID := "mock-" + request.Task.ID
	externalIssueID := "mock-issue-" + request.Task.ID
	observe(RunObservation{
		Status: "submitted",
		ProgressSummary: localized(
			config.Language,
			"演示 MultiCA 已接收任务",
			"Demo MultiCA accepted the Task",
		),
		SessionID: externalTaskID, ExternalTaskID: externalTaskID,
		ExternalIssueID: externalIssueID,
	})
	select {
	case <-ctx.Done():
		return TaskExecutionResult{Status: "cancelled", SessionID: externalTaskID}, ctx.Err()
	case <-time.After(120 * time.Millisecond):
	}
	observe(RunObservation{
		Status: "running",
		ProgressSummary: localized(
			config.Language,
			"演示执行正在生成交付物",
			"Demo execution is producing the deliverable",
		),
		CurrentActivity: localized(
			config.Language,
			"按既定角色执行任务",
			"Executing the Task under its assigned role",
		),
		SessionID: externalTaskID, ExternalTaskID: externalTaskID,
		ExternalIssueID: externalIssueID,
	})
	select {
	case <-ctx.Done():
		return TaskExecutionResult{Status: "cancelled", SessionID: externalTaskID}, ctx.Err()
	case <-time.After(120 * time.Millisecond):
	}
	resourceName := resource.DisplayName
	if resourceName == "" {
		resourceName = localized(config.Language, "演示执行资源", "Demo execution resource")
	}
	summary := resourceName + " 已完成演示执行"
	artifactName := "演示交付物"
	checkName, checkDetails := "演示目标检查", "演示验证通过，仅用于演示"
	evidenceSummary := "可重置演示证据"
	nextStep := "进入 Collie 控制面验证"
	handoff := "演示执行完成，不能绕过 Collie 验证"
	if config.Language == "en" {
		summary = resourceName + " completed the demo execution"
		artifactName = "Demo deliverable"
		checkName, checkDetails = "Demo objective check", "Demo verification passed; demo use only"
		evidenceSummary = "Resettable demo evidence"
		nextStep = "Proceed to Collie control-plane verification"
		handoff = "Demo execution finished without bypassing Collie verification"
	}
	report := ExecutionReport{
		SchemaVersion: "1.0", Outcome: "completed",
		Summary:       summary,
		CompletedWork: []string{request.Task.Objective},
		RemainingWork: []string{},
		Artifacts: []ReportArtifact{{
			Name: artifactName, URI: "mock://artifact/" + request.Task.ID,
		}},
		VerificationResults: []VerificationResult{{
			Name: checkName, Status: "passed", Details: checkDetails,
		}},
		Evidence: []ReportEvidence{{
			Kind: "mock", URI: "mock://evidence/" + request.Task.ID,
			Summary: evidenceSummary,
		}},
		Issues: []string{}, Deviations: []string{}, UnresolvedQuestions: []string{},
		NextSteps:      []string{nextStep},
		HandoffSummary: handoff,
	}
	encoded, _ := json.Marshal(report)
	observe(RunObservation{
		Status: "completed",
		ProgressSummary: localized(
			config.Language,
			"演示 MultiCA 执行结束",
			"Demo MultiCA execution finished",
		),
		SessionID: externalTaskID, ExternalTaskID: externalTaskID,
		ExternalIssueID: externalIssueID,
	})
	return TaskExecutionResult{
		Status: "completed", SessionID: externalTaskID, RawReport: string(encoded),
	}, nil
}

func (client *MultiCAClient) getJSON(
	ctx context.Context,
	config MultiCAConfig,
	path string,
	target any,
) error {
	return client.sendJSON(ctx, config, http.MethodGet, path, nil, target)
}

func (client *MultiCAClient) sendJSON(
	ctx context.Context,
	config MultiCAConfig,
	method string,
	path string,
	body any,
	target any,
) error {
	var reader io.Reader
	if body != nil {
		encoded, err := json.Marshal(body)
		if err != nil {
			return err
		}
		reader = strings.NewReader(string(encoded))
	}
	request, err := http.NewRequestWithContext(
		ctx,
		method,
		strings.TrimRight(config.BaseURL, "/")+path,
		reader,
	)
	if err != nil {
		return err
	}
	request.Header.Set("Accept", "application/json")
	request.Header.Set("X-Workspace-Slug", config.WorkspaceSlug)
	if body != nil {
		request.Header.Set("Content-Type", "application/json")
	}
	if config.Token != "" {
		request.Header.Set("Authorization", "Bearer "+config.Token)
	}
	response, err := client.httpClient.Do(request)
	if err != nil {
		return err
	}
	defer response.Body.Close()
	if response.StatusCode < 200 || response.StatusCode >= 300 {
		return fmt.Errorf("MultiCA returned HTTP %d", response.StatusCode)
	}
	if target == nil || response.StatusCode == http.StatusNoContent {
		return nil
	}
	return json.NewDecoder(io.LimitReader(response.Body, 4<<20)).Decode(target)
}

func observeMultiCATask(
	task multiCATask,
	language string,
	observe func(RunObservation),
) {
	status := mapMultiCAStatus(task.Status)
	summary := "MultiCA 任务状态：" + multiCAStatusLabel(task.Status, "zh-CN")
	if language == "en" {
		summary = "MultiCA Task status: " + multiCAStatusLabel(task.Status, "en")
	}
	activity := ""
	if status == "running" {
		activity = localized(language, "MultiCA 智能体正在执行", "MultiCA Agent is executing")
	}
	observe(RunObservation{
		Status:          status,
		ProgressSummary: summary,
		CurrentActivity: activity,
		SessionID:       task.ID,
		ExternalTaskID:  task.ID,
		ExternalIssueID: task.IssueID,
	})
}

func localized(language, chinese, english string) string {
	if language == "en" {
		return english
	}
	return chinese
}

func multiCAStatusLabel(status, language string) string {
	labels := map[string][2]string{
		"queued":                  {"已排队", "Queued"},
		"dispatched":              {"已分发", "Dispatched"},
		"waiting_local_directory": {"等待工作目录", "Waiting for work directory"},
		"running":                 {"执行中", "Running"},
		"completed":               {"已结束", "Completed"},
		"failed":                  {"失败", "Failed"},
		"cancelled":               {"已取消", "Cancelled"},
	}
	label, found := labels[status]
	if !found {
		return localized(language, "未知", "Unknown")
	}
	if language == "en" {
		return label[1]
	}
	return label[0]
}

func mapMultiCAStatus(status string) string {
	switch status {
	case "queued":
		return "submitted"
	case "dispatched", "running":
		return "running"
	case "waiting_local_directory":
		return "blocked"
	case "completed":
		return "completed"
	case "failed":
		return "failed"
	case "cancelled":
		return "cancelled"
	default:
		return "unknown"
	}
}

func isMultiCATerminal(status string) bool {
	return status == "completed" || status == "failed" || status == "cancelled"
}

func multiCATaskResult(task multiCATask) TaskExecutionResult {
	result := TaskExecutionResult{
		Status:    mapMultiCAStatus(task.Status),
		SessionID: task.ID,
		Error:     task.Error,
	}
	if len(task.Result) == 0 || string(task.Result) == "null" {
		return result
	}
	if err := json.Unmarshal(task.Result, &result.RawReport); err == nil {
		return result
	}
	var object map[string]json.RawMessage
	if json.Unmarshal(task.Result, &object) == nil {
		for _, key := range []string{"report", "output", "content", "text"} {
			if raw, found := object[key]; found && json.Unmarshal(raw, &result.RawReport) == nil {
				return result
			}
		}
	}
	result.RawReport = string(task.Result)
	return result
}
