package kernel

import (
	"context"
	"database/sql"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestReconcilerClassifiesRunConditions(t *testing.T) {
	tests := []struct {
		name        string
		observation RunObservation
		runStatus   string
		taskStatus  string
		kind        string
	}{
		{"等待输入", RunObservation{Status: "waiting_input"}, "waiting_input", "needs_attention", "input_required"},
		{"阻塞", RunObservation{Status: "blocked"}, "blocked", "needs_attention", "run_blocked"},
		{"状态未知", RunObservation{Status: "unknown"}, "unknown", "needs_attention", "status_unknown"},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			decision := ReconcileObservation(test.observation)
			if decision.RunStatus != test.runStatus ||
				decision.TaskStatus != test.taskStatus ||
				decision.InterventionKind != test.kind {
				t.Fatalf("decision = %#v", decision)
			}
		})
	}
}

func TestReconcilerDetectsStalledRun(t *testing.T) {
	decision := ReconcileStalledRun()
	if decision.RunStatus != "unknown" ||
		decision.TaskStatus != "needs_attention" ||
		decision.InterventionKind != "run_stalled" {
		t.Fatalf("decision = %#v", decision)
	}
}

func TestWaitingInputCreatesPersistentIntervention(t *testing.T) {
	store, err := OpenStore(filepath.Join(t.TempDir(), "collie.db"))
	if err != nil {
		t.Fatalf("open store: %v", err)
	}
	defer store.Close()
	mission, err := store.CreateMissionDraft(MissionDraftInput{
		Title:                  "等待补充输入",
		Objective:              "恢复原执行会话",
		Scope:                  "单个任务",
		CompletionRequirements: []string{"执行完成"},
	})
	if err != nil {
		t.Fatalf("create mission: %v", err)
	}
	if _, err := store.SavePlanDraft(
		mission.ID,
		"codex-default",
		oneTaskProposal(mission.CompletionRequirements[0].ID),
	); err != nil {
		t.Fatalf("save plan: %v", err)
	}
	if _, err := store.PublishFirstPlanVersion(mission.ID); err != nil {
		t.Fatalf("publish plan: %v", err)
	}
	tasks, err := store.ListTasks(mission.ID)
	if err != nil {
		t.Fatalf("list tasks: %v", err)
	}
	run, err := store.StartRun(tasks[0], "codex-default", t.TempDir())
	if err != nil {
		t.Fatalf("start run: %v", err)
	}
	if err := store.RecordRunObservation(run.ID, RunObservation{
		Status:          "waiting_input",
		ProgressSummary: "需要确认目标平台",
		CurrentActivity: "等待用户输入",
		SessionID:       "session-waiting",
	}); err != nil {
		t.Fatalf("record waiting input: %v", err)
	}
	state, err := store.GetExecutionState(mission.ID)
	if err != nil {
		t.Fatalf("get execution state: %v", err)
	}
	if state.Runs[0].Status != "waiting_input" ||
		state.Runs[0].SessionID != "session-waiting" ||
		state.Tasks[0].Status != "needs_attention" ||
		len(state.Interventions) != 1 ||
		state.Interventions[0].Kind != "input_required" {
		t.Fatalf("waiting state = %#v", state)
	}
}

func TestRestartMarksActiveRunUnknownWithoutGuessingCompletion(t *testing.T) {
	path := filepath.Join(t.TempDir(), "collie.db")
	store, err := OpenStore(path)
	if err != nil {
		t.Fatalf("open store: %v", err)
	}
	mission, task := createRunnableTask(t, store, "重启恢复")
	run, err := store.StartRun(task, "codex-default", t.TempDir())
	if err != nil {
		t.Fatalf("start run: %v", err)
	}
	if err := store.RecordRunObservation(run.ID, RunObservation{
		Status:          "running",
		ProgressSummary: "正在执行",
		CurrentActivity: "修改代码",
	}); err != nil {
		t.Fatalf("record progress: %v", err)
	}
	if err := store.Close(); err != nil {
		t.Fatalf("close store: %v", err)
	}

	reopened, err := OpenStore(path)
	if err != nil {
		t.Fatalf("reopen store: %v", err)
	}
	defer reopened.Close()
	state, err := reopened.GetExecutionState(mission.ID)
	if err != nil {
		t.Fatalf("get recovered state: %v", err)
	}
	if state.Runs[0].Status != "unknown" ||
		state.Tasks[0].Status != "needs_attention" ||
		len(state.Interventions) != 1 ||
		state.Interventions[0].Kind != "status_unknown" {
		t.Fatalf("recovered state = %#v", state)
	}
}

func createRunnableTask(
	t *testing.T,
	store *Store,
	title string,
) (MissionDraft, TaskRecord) {
	t.Helper()
	mission, err := store.CreateMissionDraft(MissionDraftInput{
		Title:                  title,
		Objective:              "执行并恢复任务",
		Scope:                  "单个任务",
		CompletionRequirements: []string{"执行完成"},
	})
	if err != nil {
		t.Fatalf("create mission: %v", err)
	}
	if _, err := store.SavePlanDraft(
		mission.ID,
		"codex-default",
		oneTaskProposal(mission.CompletionRequirements[0].ID),
	); err != nil {
		t.Fatalf("save plan: %v", err)
	}
	if _, err := store.PublishFirstPlanVersion(mission.ID); err != nil {
		t.Fatalf("publish plan: %v", err)
	}
	tasks, err := store.ListTasks(mission.ID)
	if err != nil {
		t.Fatalf("list tasks: %v", err)
	}
	return mission, tasks[0]
}

func TestRecoveryRunPreservesHistoryAndCanResumeSession(t *testing.T) {
	store, err := OpenStore(filepath.Join(t.TempDir(), "collie.db"))
	if err != nil {
		t.Fatalf("open store: %v", err)
	}
	defer store.Close()
	mission, task := createRunnableTask(t, store, "恢复会话")
	first, err := store.StartRun(task, "claude-default", t.TempDir())
	if err != nil {
		t.Fatalf("start first run: %v", err)
	}
	if err := store.FinishRun(first, TaskExecutionResult{
		Status:    "failed",
		SessionID: "claude-session-1",
		Error:     "测试失败",
	}, nil); err != nil {
		t.Fatalf("finish first run: %v", err)
	}

	second, recovery, err := store.StartRecoveryRun(first.ID, true)
	if err != nil {
		t.Fatalf("start recovery run: %v", err)
	}
	state, err := store.GetExecutionState(mission.ID)
	if err != nil {
		t.Fatalf("get state: %v", err)
	}
	if len(state.Runs) != 2 ||
		state.Runs[0].Status != "failed" ||
		state.Runs[0].Error != "测试失败" ||
		second.Attempt != 2 ||
		recovery.ResumeSessionID != "claude-session-1" ||
		recovery.RuntimeID != "claude-default" {
		t.Fatalf("recovery state = %#v, context = %#v", state, recovery)
	}
}

func TestFailedRunCreatesIntervention(t *testing.T) {
	store, err := OpenStore(filepath.Join(t.TempDir(), "collie.db"))
	if err != nil {
		t.Fatalf("open store: %v", err)
	}
	defer store.Close()
	mission, task := createRunnableTask(t, store, "失败干预")
	run, err := store.StartRun(task, "codex-default", t.TempDir())
	if err != nil {
		t.Fatalf("start run: %v", err)
	}
	if err := store.FinishRun(run, TaskExecutionResult{
		Status: "failed",
		Error:  "编译失败",
	}, nil); err != nil {
		t.Fatalf("finish failed run: %v", err)
	}
	state, err := store.GetExecutionState(mission.ID)
	if err != nil {
		t.Fatalf("get state: %v", err)
	}
	if state.Runs[0].Status != "failed" ||
		state.Tasks[0].Status != "needs_attention" ||
		len(state.Interventions) != 1 ||
		state.Interventions[0].Kind != "run_failed" {
		t.Fatalf("failed state = %#v", state)
	}
}

func TestBlockedExecutionReportDoesNotEnterVerification(t *testing.T) {
	store, err := OpenStore(filepath.Join(t.TempDir(), "collie.db"))
	if err != nil {
		t.Fatalf("open store: %v", err)
	}
	defer store.Close()
	mission, task := createRunnableTask(t, store, "报告阻塞")
	run, err := store.StartRun(task, "codex-default", t.TempDir())
	if err != nil {
		t.Fatalf("start run: %v", err)
	}
	report := strings.Replace(
		validExecutionReport(),
		`"outcome":"completed"`,
		`"outcome":"blocked"`,
		1,
	)
	if err := store.FinishRun(run, TaskExecutionResult{
		Status: "completed", RawReport: report,
	}, nil); err != nil {
		t.Fatalf("finish blocked report: %v", err)
	}
	state, err := store.GetExecutionState(mission.ID)
	if err != nil {
		t.Fatalf("get state: %v", err)
	}
	if state.Runs[0].Status != "blocked" ||
		state.Tasks[0].Status != "needs_attention" ||
		state.Interventions[0].Kind != "run_blocked" {
		t.Fatalf("blocked report state = %#v", state)
	}
}

func TestLateOldRunResultCannotOverwriteRecoveryAttempt(t *testing.T) {
	store, err := OpenStore(filepath.Join(t.TempDir(), "collie.db"))
	if err != nil {
		t.Fatalf("open store: %v", err)
	}
	defer store.Close()
	mission, task := createRunnableTask(t, store, "晚到结果")
	first, err := store.StartRun(task, "codex-default", t.TempDir())
	if err != nil {
		t.Fatalf("start first run: %v", err)
	}
	if err := store.RecordRunObservation(first.ID, RunObservation{
		Status:          "blocked",
		ProgressSummary: "等待依赖",
	}); err != nil {
		t.Fatalf("block first run: %v", err)
	}
	if _, _, err := store.StartRecoveryRun(first.ID, false); err != nil {
		t.Fatalf("start recovery: %v", err)
	}
	if err := store.FinishRun(first, TaskExecutionResult{
		Status:    "completed",
		RawReport: validExecutionReport(),
	}, nil); err != nil {
		t.Fatalf("record late result: %v", err)
	}
	state, err := store.GetExecutionState(mission.ID)
	if err != nil {
		t.Fatalf("get state: %v", err)
	}
	if state.Tasks[0].Status != "running" || len(state.Runs) != 2 {
		t.Fatalf("late result overwrote current Task: %#v", state)
	}
}

func TestLateOldObservationCannotCreateCurrentIntervention(t *testing.T) {
	store, err := OpenStore(filepath.Join(t.TempDir(), "collie.db"))
	if err != nil {
		t.Fatalf("open store: %v", err)
	}
	defer store.Close()
	mission, task := createRunnableTask(t, store, "晚到观察")
	first, err := store.StartRun(task, "codex-default", t.TempDir())
	if err != nil {
		t.Fatalf("start first run: %v", err)
	}
	if err := store.RecordRunObservation(first.ID, RunObservation{
		Status: "blocked", ProgressSummary: "旧阻塞",
	}); err != nil {
		t.Fatalf("block first run: %v", err)
	}
	if _, _, err := store.StartRecoveryRun(first.ID, false); err != nil {
		t.Fatalf("start recovery: %v", err)
	}
	if err := store.RecordRunObservation(first.ID, RunObservation{
		Status: "waiting_input", ProgressSummary: "晚到输入请求",
	}); err != nil {
		t.Fatalf("record late observation: %v", err)
	}
	state, err := store.GetExecutionState(mission.ID)
	if err != nil {
		t.Fatalf("get state: %v", err)
	}
	open := 0
	for _, intervention := range state.Interventions {
		if intervention.Status == "open" {
			open++
		}
	}
	if state.Tasks[0].Status != "running" || open != 0 {
		t.Fatalf("late observation changed current state: %#v", state)
	}
}

func validExecutionReport() string {
	return `{
		"schema_version":"1.0",
		"outcome":"completed",
		"summary":"已完成",
		"completed_work":[],
		"remaining_work":[],
		"artifacts":[],
		"verification_results":[],
		"evidence":[],
		"issues":[],
		"deviations":[],
		"unresolved_questions":[],
		"next_steps":[],
		"handoff_summary":"等待验证"
	}`
}

func TestCancelRunIsExplicitAndIdempotent(t *testing.T) {
	store, err := OpenStore(filepath.Join(t.TempDir(), "collie.db"))
	if err != nil {
		t.Fatalf("open store: %v", err)
	}
	defer store.Close()
	mission, task := createRunnableTask(t, store, "取消执行")
	run, err := store.StartRun(task, "codex-default", t.TempDir())
	if err != nil {
		t.Fatalf("start run: %v", err)
	}
	if err := store.CancelRun(run.ID); err != nil {
		t.Fatalf("cancel run: %v", err)
	}
	if err := store.CancelRun(run.ID); err != nil {
		t.Fatalf("repeat cancel: %v", err)
	}
	state, err := store.GetExecutionState(mission.ID)
	if err != nil {
		t.Fatalf("get state: %v", err)
	}
	if state.Runs[0].Status != "cancelled" ||
		state.Tasks[0].Status != "cancelled" {
		t.Fatalf("cancelled state = %#v", state)
	}
}

func TestStalledRunEntersInterventionCenter(t *testing.T) {
	store, err := OpenStore(filepath.Join(t.TempDir(), "collie.db"))
	if err != nil {
		t.Fatalf("open store: %v", err)
	}
	defer store.Close()
	mission, task := createRunnableTask(t, store, "停滞识别")
	if _, err := store.StartRun(task, "codex-default", t.TempDir()); err != nil {
		t.Fatalf("start run: %v", err)
	}
	if err := store.ReconcileStalledRuns(time.Now().Add(time.Minute)); err != nil {
		t.Fatalf("reconcile stalled runs: %v", err)
	}
	state, err := store.GetExecutionState(mission.ID)
	if err != nil {
		t.Fatalf("get state: %v", err)
	}
	if state.Runs[0].Status != "unknown" ||
		state.Interventions[0].Kind != "run_stalled" {
		t.Fatalf("stalled state = %#v", state)
	}
}

func TestReconcilerLoopStopsWithKernel(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if err := RunReconciler(ctx, nil, time.Minute, time.Minute); err != nil {
		t.Fatalf("stopped reconciler = %v", err)
	}
}

func TestOpenStoreMigratesExecutionBindingOptions(t *testing.T) {
	path := filepath.Join(t.TempDir(), "collie.db")
	legacy, err := sql.Open("sqlite", path)
	if err != nil {
		t.Fatalf("open legacy database: %v", err)
	}
	if _, err := legacy.Exec(
		`CREATE TABLE execution_bindings (
			id TEXT PRIMARY KEY,
			task_id TEXT NOT NULL,
			executor_type TEXT NOT NULL,
			runtime_id TEXT NOT NULL,
			workspace TEXT NOT NULL,
			created_at TEXT NOT NULL
		)`,
	); err != nil {
		t.Fatalf("create legacy binding table: %v", err)
	}
	legacy.Close()

	store, err := OpenStore(path)
	if err != nil {
		t.Fatalf("migrate store: %v", err)
	}
	defer store.Close()
	_, task := createRunnableTask(t, store, "迁移执行配置")
	if _, err := store.StartRunWithOptions(
		task,
		"codex-default",
		t.TempDir(),
		"gpt-5",
		"high",
	); err != nil {
		t.Fatalf("start run with migrated options: %v", err)
	}
}
