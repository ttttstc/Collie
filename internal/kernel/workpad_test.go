package kernel

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestExecutionWorkpadPersistsAcrossKernelRestart(t *testing.T) {
	databasePath := filepath.Join(t.TempDir(), "collie.db")
	store, err := OpenStore(databasePath)
	if err != nil {
		t.Fatalf("open store: %v", err)
	}
	mission, task := createRunnableTask(t, store, "持续工作台")
	workpad, err := store.GetExecutionWorkpad(task.ID)
	if err != nil {
		t.Fatalf("get workpad: %v", err)
	}
	if workpad.TaskID != task.ID || workpad.Revision != 1 {
		t.Fatalf("initial workpad = %#v", workpad)
	}
	workpad.Steps = []string{"实现数据模型", "接入桌面端"}
	workpad.VerificationProgress = []string{"目标测试待运行"}
	workpad.Notes = []string{"保持最小实现"}
	workpad.Confusions = []string{"真实环境地址待确认"}
	workpad.HandoffSummary = "数据模型已完成，下一步接入界面"
	updated, err := store.UpdateExecutionWorkpad(task.ID, workpad)
	if err != nil {
		t.Fatalf("update workpad: %v", err)
	}
	if updated.Revision != 2 {
		t.Fatalf("updated revision = %d", updated.Revision)
	}
	if err := store.Close(); err != nil {
		t.Fatalf("close store: %v", err)
	}
	reopened, err := OpenStore(databasePath)
	if err != nil {
		t.Fatalf("reopen store: %v", err)
	}
	defer reopened.Close()
	restored, err := reopened.GetExecutionWorkpad(task.ID)
	if err != nil {
		t.Fatalf("restore workpad: %v", err)
	}
	if restored.HandoffSummary != workpad.HandoffSummary ||
		len(restored.Steps) != 2 ||
		len(restored.Confusions) != 1 ||
		restored.Revision != 2 {
		t.Fatalf("restored workpad = %#v", restored)
	}
	state, err := reopened.GetPlanState(mission.ID)
	if err != nil || state.CurrentVersion == nil ||
		state.CurrentVersion.Proposal.Summary != "执行一个任务" {
		t.Fatalf("workpad modified plan: %#v, err=%v", state, err)
	}
}

func TestExecutionReportUpdatesWorkpadAndNextExecutorReceivesHandoff(t *testing.T) {
	store, err := OpenStore(filepath.Join(t.TempDir(), "collie.db"))
	if err != nil {
		t.Fatalf("open store: %v", err)
	}
	defer store.Close()
	mission, task := createRunnableTask(t, store, "跨执行者交接")
	first, err := store.StartRun(task, "codex-default", t.TempDir())
	if err != nil {
		t.Fatalf("start first run: %v", err)
	}
	report := strings.Replace(validExecutionReport(), `"outcome":"completed"`, `"outcome":"partial"`, 1)
	report = strings.Replace(report, `"handoff_summary":"等待验证"`, `"handoff_summary":"CLI 已完成数据层，界面仍待接入"`, 1)
	report = strings.Replace(report, `"completed_work":[]`, `"completed_work":["完成数据层"]`, 1)
	report = strings.Replace(
		report,
		`"verification_results":[]`,
		`"verification_results":[{"name":"数据测试","status":"passed","details":"通过"}]`,
		1,
	)
	report = strings.Replace(
		report,
		`"unresolved_questions":[]`,
		`"unresolved_questions":["界面状态待确认"]`,
		1,
	)
	if err := store.FinishRun(first, TaskExecutionResult{
		Status: "completed", SessionID: "cli-session", RawReport: report,
	}, nil); err != nil {
		t.Fatalf("finish first run: %v", err)
	}
	workpad, err := store.GetExecutionWorkpad(task.ID)
	if err != nil {
		t.Fatalf("get updated workpad: %v", err)
	}
	if workpad.HandoffSummary != "CLI 已完成数据层，界面仍待接入" ||
		workpad.SourceRunID != first.ID ||
		workpad.SourceBindingID != first.BindingID ||
		len(workpad.Steps) != 1 ||
		len(workpad.VerificationProgress) != 1 ||
		len(workpad.Confusions) != 1 {
		t.Fatalf("report workpad = %#v", workpad)
	}

	captured := make(chan TaskExecutionRequest, 1)
	provider := &fakeMultiCAProvider{
		resources: []ExecutionResource{{
			ID: "squad-1", Type: "multica_squad", DisplayName: "交付小队", Available: true,
		}},
		execute: func(
			_ context.Context,
			_ MultiCAConfig,
			request TaskExecutionRequest,
			_ ExecutionResource,
			_ func(RunObservation),
		) (TaskExecutionResult, error) {
			captured <- request
			return TaskExecutionResult{Status: "cancelled"}, nil
		},
	}
	settings, _ := store.Settings()
	settings.MultiCAMockEnabled = true
	if err := store.UpdateSettings(settings); err != nil {
		t.Fatalf("enable MultiCA: %v", err)
	}
	server := httptest.NewServer(NewServer(store, WithMultiCAProvider(provider)).Handler())
	defer server.Close()
	response, err := http.Post(
		server.URL+"/api/tasks/"+task.ID+"/runs",
		"application/json",
		bytes.NewBufferString(`{"executor_type":"multica_squad","executor_id":"squad-1"}`),
	)
	if err != nil {
		t.Fatalf("start switched executor: %v", err)
	}
	defer response.Body.Close()
	if response.StatusCode != http.StatusAccepted {
		t.Fatalf("switch status = %d", response.StatusCode)
	}
	select {
	case request := <-captured:
		if !strings.Contains(request.Prompt, workpad.HandoffSummary) ||
			!strings.Contains(request.Prompt, "执行工作台") {
			t.Fatalf("handoff was not injected:\n%s", request.Prompt)
		}
	case <-time.After(time.Second):
		t.Fatal("MultiCA provider was not called")
	}
	state, err := store.GetExecutionState(mission.ID)
	if err != nil {
		t.Fatalf("execution state: %v", err)
	}
	if len(state.Bindings) != 2 ||
		state.Bindings[0].ExecutorType != "local_cli" ||
		state.Bindings[1].ExecutorType != "multica_squad" ||
		state.Bindings[1].Attempt != 2 {
		t.Fatalf("binding history = %#v", state.Bindings)
	}
}

func TestDirectCLIRetryReceivesPriorHandoff(t *testing.T) {
	store, err := OpenStore(filepath.Join(t.TempDir(), "collie.db"))
	if err != nil {
		t.Fatalf("open store: %v", err)
	}
	defer store.Close()
	_, task := createRunnableTask(t, store, "直接命令行重试")
	first, err := store.StartRun(task, "codex-default", t.TempDir())
	if err != nil {
		t.Fatalf("start first run: %v", err)
	}
	report := strings.Replace(validExecutionReport(), `"outcome":"completed"`, `"outcome":"partial"`, 1)
	report = strings.Replace(report, `"handoff_summary":"等待验证"`, `"handoff_summary":"保留已完成的数据迁移"`, 1)
	if err := store.FinishRun(first, TaskExecutionResult{
		Status: "completed", RawReport: report,
	}, nil); err != nil {
		t.Fatalf("finish first run: %v", err)
	}
	captured := make(chan TaskExecutionRequest, 1)
	executor := TaskExecutorFunc(func(
		_ context.Context,
		request TaskExecutionRequest,
		_ func(RunObservation),
	) (TaskExecutionResult, error) {
		captured <- request
		return TaskExecutionResult{Status: "cancelled"}, nil
	})
	server := httptest.NewServer(
		NewServer(store, WithTaskExecutor(executor, t.TempDir())).Handler(),
	)
	defer server.Close()
	response, err := http.Post(
		server.URL+"/api/tasks/"+task.ID+"/runs",
		"application/json",
		bytes.NewBufferString(`{"runtime_id":"claude-default"}`),
	)
	if err != nil {
		t.Fatalf("retry direct CLI: %v", err)
	}
	response.Body.Close()
	if response.StatusCode != http.StatusAccepted {
		t.Fatalf("retry status = %d", response.StatusCode)
	}
	select {
	case request := <-captured:
		if !strings.Contains(request.Prompt, "保留已完成的数据迁移") {
			t.Fatalf("direct retry omitted handoff:\n%s", request.Prompt)
		}
	case <-time.After(time.Second):
		t.Fatal("direct CLI executor was not called")
	}
}

func TestWorkpadAPIDoesNotAcceptPlanFields(t *testing.T) {
	store, err := OpenStore(filepath.Join(t.TempDir(), "collie.db"))
	if err != nil {
		t.Fatalf("open store: %v", err)
	}
	defer store.Close()
	_, task := createRunnableTask(t, store, "工作台边界")
	server := httptest.NewServer(NewServer(store).Handler())
	defer server.Close()

	request, err := http.NewRequest(
		http.MethodPut,
		server.URL+"/api/tasks/"+task.ID+"/workpad",
		bytes.NewBufferString(`{
			"steps":["执行"],
			"verification_progress":[],
			"notes":[],
			"confusions":[],
			"handoff_summary":"继续执行",
			"completion_requirements":["降低要求"]
		}`),
	)
	if err != nil {
		t.Fatalf("create request: %v", err)
	}
	request.Header.Set("Content-Type", "application/json")
	response, err := http.DefaultClient.Do(request)
	if err != nil {
		t.Fatalf("update workpad: %v", err)
	}
	response.Body.Close()
	if response.StatusCode != http.StatusBadRequest {
		t.Fatalf("status = %d, want 400", response.StatusCode)
	}
	workpad, err := store.GetExecutionWorkpad(task.ID)
	if err != nil {
		t.Fatalf("get unchanged workpad: %v", err)
	}
	encoded, _ := json.Marshal(workpad)
	if strings.Contains(string(encoded), "降低要求") {
		t.Fatalf("workpad accepted plan mutation: %s", encoded)
	}
}
