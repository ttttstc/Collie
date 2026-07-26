package kernel

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/gorilla/websocket"
)

type fakeMultiCAProvider struct {
	resources    []ExecutionResource
	execute      func(context.Context, MultiCAConfig, TaskExecutionRequest, ExecutionResource, func(RunObservation)) (TaskExecutionResult, error)
	supplemented string
	cancelled    string
}

func (provider *fakeMultiCAProvider) Discover(
	_ context.Context,
	_ MultiCAConfig,
) ([]ExecutionResource, error) {
	return provider.resources, nil
}

func (provider *fakeMultiCAProvider) Execute(
	ctx context.Context,
	config MultiCAConfig,
	request TaskExecutionRequest,
	resource ExecutionResource,
	observe func(RunObservation),
) (TaskExecutionResult, error) {
	return provider.execute(ctx, config, request, resource, observe)
}

func (provider *fakeMultiCAProvider) Supplement(
	_ context.Context,
	_ MultiCAConfig,
	_ string,
	content string,
) error {
	provider.supplemented = content
	return nil
}

func (provider *fakeMultiCAProvider) Cancel(
	_ context.Context,
	_ MultiCAConfig,
	taskID string,
) error {
	provider.cancelled = taskID
	return nil
}

func TestMultiCAClientDiscoversAgentsAndSquads(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(writer http.ResponseWriter, request *http.Request) {
		if request.Header.Get("Authorization") != "Bearer test-token" ||
			request.Header.Get("X-Workspace-Slug") != "collie" {
			http.Error(writer, "missing auth", http.StatusUnauthorized)
			return
		}
		switch request.URL.Path {
		case "/api/agents":
			writeJSON(writer, http.StatusOK, []map[string]any{{
				"id": "agent-1", "name": "实现工程师", "archived_at": nil,
			}})
		case "/api/squads":
			writeJSON(writer, http.StatusOK, []map[string]any{{
				"id": "squad-1", "name": "交付小队", "archived_at": nil,
			}})
		default:
			http.NotFound(writer, request)
		}
	}))
	defer server.Close()

	client := NewMultiCAClient(nil)
	resources, err := client.Discover(context.Background(), MultiCAConfig{
		BaseURL:       server.URL,
		WorkspaceSlug: "collie",
		Token:         "test-token",
	})
	if err != nil {
		t.Fatalf("discover resources: %v", err)
	}
	if len(resources) != 2 ||
		resources[0].ID != "agent-1" ||
		resources[0].Type != "multica_agent" ||
		resources[1].ID != "squad-1" ||
		resources[1].Type != "multica_squad" {
		t.Fatalf("resources = %#v", resources)
	}
}

func TestMultiCAClientUsesRealtimeThenSnapshotAfterDisconnect(t *testing.T) {
	var snapshotCalls atomic.Int32
	upgrader := websocket.Upgrader{CheckOrigin: func(*http.Request) bool { return true }}
	report := validExecutionReport()
	server := httptest.NewServer(http.HandlerFunc(func(writer http.ResponseWriter, request *http.Request) {
		switch request.URL.Path {
		case "/api/issues/quick-create":
			var body map[string]any
			if err := json.NewDecoder(request.Body).Decode(&body); err != nil {
				t.Fatalf("decode submission: %v", err)
			}
			if body["agent_id"] != "agent-1" ||
				!strings.Contains(body["prompt"].(string), "结构化报告") {
				t.Fatalf("submission = %#v", body)
			}
			writeJSON(writer, http.StatusOK, map[string]string{"task_id": "external-task-1"})
		case "/ws":
			connection, err := upgrader.Upgrade(writer, request, nil)
			if err != nil {
				return
			}
			defer connection.Close()
			_, authFrame, err := connection.ReadMessage()
			if err != nil || !strings.Contains(string(authFrame), "test-token") {
				t.Fatalf("auth frame = %q, err = %v", authFrame, err)
			}
			_ = connection.WriteJSON(map[string]any{"type": "auth_ack", "payload": map[string]any{}})
			_ = connection.WriteJSON(map[string]any{
				"type": "task:running",
				"payload": map[string]any{
					"task_id":  "external-task-1",
					"agent_id": "agent-1",
					"issue_id": "external-issue-1",
					"status":   "running",
				},
			})
			_ = connection.WriteJSON(map[string]any{
				"type": "task:message",
				"payload": map[string]any{
					"task_id": "external-task-1", "issue_id": "external-issue-1",
					"content": "正在实现",
				},
			})
		case "/api/agent-task-snapshot":
			snapshotCalls.Add(1)
			writeJSON(writer, http.StatusOK, []map[string]any{{
				"id":       "external-task-1",
				"agent_id": "agent-1",
				"issue_id": "external-issue-1",
				"status":   "completed",
				"result":   report,
			}})
		default:
			http.NotFound(writer, request)
		}
	}))
	defer server.Close()

	client := NewMultiCAClient(nil)
	var observations []RunObservation
	result, err := client.Execute(
		context.Background(),
		MultiCAConfig{
			BaseURL:       server.URL,
			WorkspaceSlug: "collie",
			Token:         "test-token",
		},
		TaskExecutionRequest{Prompt: "请返回结构化报告"},
		ExecutionResource{ID: "agent-1", Type: "multica_agent"},
		func(observation RunObservation) {
			observations = append(observations, observation)
		},
	)
	if err != nil {
		t.Fatalf("execute: %v", err)
	}
	if result.Status != "completed" ||
		result.SessionID != "external-task-1" ||
		result.RawReport != report ||
		snapshotCalls.Load() == 0 {
		t.Fatalf("result = %#v, snapshots = %d", result, snapshotCalls.Load())
	}
	if len(observations) < 3 ||
		observations[1].Status != "running" ||
		observations[1].ExternalIssueID != "external-issue-1" ||
		observations[len(observations)-1].Status != "completed" {
		t.Fatalf("observations = %#v", observations)
	}
	for _, observation := range observations {
		if observation.Status == "unknown" {
			t.Fatalf("progress event became unknown: %#v", observations)
		}
	}
}

func TestMultiCAClientForwardsInputAndCancellation(t *testing.T) {
	var commentSeen atomic.Bool
	var cancelSeen atomic.Bool
	server := httptest.NewServer(http.HandlerFunc(func(writer http.ResponseWriter, request *http.Request) {
		switch request.URL.Path {
		case "/api/issues/issue-1/comments":
			commentSeen.Store(true)
			writer.WriteHeader(http.StatusCreated)
		case "/api/tasks/task-1/cancel":
			cancelSeen.Store(true)
			writer.WriteHeader(http.StatusOK)
		default:
			http.NotFound(writer, request)
		}
	}))
	defer server.Close()

	client := NewMultiCAClient(nil)
	config := MultiCAConfig{BaseURL: server.URL, WorkspaceSlug: "collie"}
	if err := client.Supplement(context.Background(), config, "issue-1", "补充约束"); err != nil {
		t.Fatalf("supplement: %v", err)
	}
	if err := client.Cancel(context.Background(), config, "task-1"); err != nil {
		t.Fatalf("cancel: %v", err)
	}
	if !commentSeen.Load() || !cancelSeen.Load() {
		t.Fatalf("comment = %t, cancel = %t", commentSeen.Load(), cancelSeen.Load())
	}
}

func TestMultiCAStatusMappingNeverApprovesTask(t *testing.T) {
	for status, expected := range map[string]string{
		"queued":                  "submitted",
		"dispatched":              "running",
		"waiting_local_directory": "blocked",
		"running":                 "running",
		"completed":               "completed",
		"failed":                  "failed",
		"cancelled":               "cancelled",
		"new_status":              "unknown",
	} {
		if got := mapMultiCAStatus(status); got != expected {
			t.Fatalf("map status %q = %q, want %q", status, got, expected)
		}
	}
}

func TestMultiCAPollingHonorsCancellation(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(writer http.ResponseWriter, request *http.Request) {
		switch request.URL.Path {
		case "/api/issues/quick-create":
			writeJSON(writer, http.StatusOK, map[string]string{"task_id": "task-1"})
		case "/ws":
			http.Error(writer, "no realtime", http.StatusServiceUnavailable)
		case "/api/agent-task-snapshot":
			writeJSON(writer, http.StatusOK, []map[string]any{{
				"id": "task-1", "agent_id": "agent-1", "issue_id": "issue-1", "status": "running",
			}})
		case "/api/tasks/task-1/cancel":
			writer.WriteHeader(http.StatusOK)
		default:
			http.NotFound(writer, request)
		}
	}))
	defer server.Close()

	ctx, cancel := context.WithTimeout(context.Background(), 25*time.Millisecond)
	defer cancel()
	client := NewMultiCAClient(nil)
	result, err := client.Execute(
		ctx,
		MultiCAConfig{BaseURL: server.URL, WorkspaceSlug: "collie"},
		TaskExecutionRequest{Prompt: "执行"},
		ExecutionResource{ID: "agent-1", Type: "multica_agent"},
		func(RunObservation) {},
	)
	if err == nil || result.Status != "cancelled" {
		t.Fatalf("result = %#v, err = %v", result, err)
	}
}

func TestKernelExecutesTaskThroughMultiCAWithoutApprovingIt(t *testing.T) {
	store, err := OpenStore(filepath.Join(t.TempDir(), "collie.db"))
	if err != nil {
		t.Fatalf("open store: %v", err)
	}
	defer store.Close()
	mission, task := createRunnableTask(t, store, "MultiCA 执行")
	settings, err := store.Settings()
	if err != nil {
		t.Fatalf("settings: %v", err)
	}
	settings.MultiCABaseURL = "https://multica.example"
	settings.MultiCAWorkspaceSlug = "delivery"
	settings.MultiCATokenEnv = "TEST_MULTICA_TOKEN"
	if err := store.UpdateSettings(settings); err != nil {
		t.Fatalf("update settings: %v", err)
	}
	t.Setenv("TEST_MULTICA_TOKEN", "secret")

	provider := &fakeMultiCAProvider{
		resources: []ExecutionResource{{
			ID: "agent-1", Type: "multica_agent", DisplayName: "实现工程师", Available: true,
		}},
		execute: func(
			_ context.Context,
			config MultiCAConfig,
			request TaskExecutionRequest,
			resource ExecutionResource,
			observe func(RunObservation),
		) (TaskExecutionResult, error) {
			if config.Token != "secret" ||
				resource.ID != "agent-1" ||
				!strings.Contains(request.Prompt, "MultiCA 执行") {
				t.Fatalf("execute config=%#v resource=%#v request=%#v", config, resource, request)
			}
			observe(RunObservation{
				Status:          "running",
				ProgressSummary: "外部 Agent 正在执行",
				ExternalTaskID:  "external-task-1",
				ExternalIssueID: "external-issue-1",
				SessionID:       "external-task-1",
			})
			return TaskExecutionResult{
				Status: "completed", SessionID: "external-task-1",
				RawReport: validExecutionReport(),
			}, nil
		},
	}
	server := httptest.NewServer(NewServer(store, WithMultiCAProvider(provider)).Handler())
	defer server.Close()

	var resources []ExecutionResource
	getJSON(t, server.URL+"/api/execution-resources", &resources)
	if len(resources) != 1 || resources[0].ID != "agent-1" {
		t.Fatalf("resources = %#v", resources)
	}
	response, err := http.Post(
		server.URL+"/api/tasks/"+task.ID+"/runs",
		"application/json",
		bytes.NewBufferString(`{"executor_type":"multica_agent","executor_id":"agent-1"}`),
	)
	if err != nil {
		t.Fatalf("start MultiCA run: %v", err)
	}
	defer response.Body.Close()
	if response.StatusCode != http.StatusAccepted {
		t.Fatalf("start status = %d", response.StatusCode)
	}

	state := waitForRunStatus(t, store, mission.ID, "succeeded")
	if state.Tasks[0].Status != "verifying" ||
		state.Runs[0].ExecutorType != "multica_agent" ||
		state.Runs[0].ExecutorID != "agent-1" ||
		state.Runs[0].ExternalTaskID != "external-task-1" ||
		state.Runs[0].ExternalIssueID != "external-issue-1" {
		t.Fatalf("MultiCA state = %#v", state)
	}
}

func TestKernelForwardsInputToActiveMultiCARun(t *testing.T) {
	store, err := OpenStore(filepath.Join(t.TempDir(), "collie.db"))
	if err != nil {
		t.Fatalf("open store: %v", err)
	}
	defer store.Close()
	mission, task := createRunnableTask(t, store, "补充输入")
	settings, _ := store.Settings()
	settings.MultiCABaseURL = "https://multica.example"
	settings.MultiCAWorkspaceSlug = "delivery"
	if err := store.UpdateSettings(settings); err != nil {
		t.Fatalf("update settings: %v", err)
	}
	release := make(chan struct{})
	provider := &fakeMultiCAProvider{
		resources: []ExecutionResource{{
			ID: "squad-1", Type: "multica_squad", DisplayName: "交付小队", Available: true,
		}},
		execute: func(
			ctx context.Context,
			_ MultiCAConfig,
			_ TaskExecutionRequest,
			_ ExecutionResource,
			observe func(RunObservation),
		) (TaskExecutionResult, error) {
			observe(RunObservation{
				Status: "running", ExternalTaskID: "task-1",
				ExternalIssueID: "issue-1", SessionID: "task-1",
			})
			select {
			case <-release:
				return TaskExecutionResult{Status: "cancelled"}, nil
			case <-ctx.Done():
				return TaskExecutionResult{Status: "cancelled"}, ctx.Err()
			}
		},
	}
	server := httptest.NewServer(NewServer(store, WithMultiCAProvider(provider)).Handler())
	defer server.Close()
	response, err := http.Post(
		server.URL+"/api/tasks/"+task.ID+"/runs",
		"application/json",
		bytes.NewBufferString(`{"executor_type":"multica_squad","executor_id":"squad-1"}`),
	)
	if err != nil {
		t.Fatalf("start: %v", err)
	}
	var run RunRecord
	if err := json.NewDecoder(response.Body).Decode(&run); err != nil {
		t.Fatalf("decode run: %v", err)
	}
	response.Body.Close()
	deadline := time.Now().Add(time.Second)
	for {
		state, _ := store.GetExecutionState(mission.ID)
		if len(state.Runs) == 1 && state.Runs[0].ExternalIssueID == "issue-1" {
			break
		}
		if time.Now().After(deadline) {
			t.Fatal("external reference was not persisted")
		}
		time.Sleep(5 * time.Millisecond)
	}
	inputResponse, err := http.Post(
		server.URL+"/api/runs/"+run.ID+"/input",
		"application/json",
		bytes.NewBufferString(`{"content":"目标平台是 Windows"}`),
	)
	if err != nil {
		t.Fatalf("supplement: %v", err)
	}
	inputResponse.Body.Close()
	close(release)
	if inputResponse.StatusCode != http.StatusAccepted ||
		provider.supplemented != "目标平台是 Windows" {
		t.Fatalf("status=%d supplemented=%q", inputResponse.StatusCode, provider.supplemented)
	}
}
