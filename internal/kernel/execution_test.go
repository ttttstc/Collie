package kernel

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestPromptPackagerIncludesTaskCommitmentsAndExcludesUnrelatedTasks(t *testing.T) {
	mission := MissionDraft{
		ID:          "mission-1",
		Title:       "发布 Collie MVP",
		Objective:   "完成桌面端项目执行闭环",
		Scope:       "本地单用户桌面端",
		Constraints: []string{"默认中文", "最终验收不可绕过"},
		CompletionRequirements: []CompletionRequirement{{
			ID:          "requirement-1",
			Description: "直接 CLI 执行结果可验证",
		}},
	}
	version := PlanVersion{
		ID:      "plan-1",
		Version: 1,
		Proposal: PlanProposal{
			Summary: "完成直接 CLI 执行",
			Stages: []PlanStage{{
				ID:        "stage-1",
				Title:     "实现",
				Objective: "打通执行链路",
				Tasks: []PlanTask{
					{
						ID:        "task-current",
						Title:     "实现直接 CLI Adapter",
						Objective: "执行 Task 并返回结构化报告",
						Role:      "implementation",
						DependsOn: []string{},
					},
					{
						ID:        "task-unrelated",
						Title:     "重做产品品牌",
						Objective: "与当前执行无关",
						Role:      "design",
						DependsOn: []string{},
					},
				},
			}},
			AcceptancePlan: AcceptancePlan{
				Checks: []AcceptanceCheck{{
					RequirementID:      "requirement-1",
					VerificationMethod: "运行集成测试",
					RequiredEvidence:   "测试报告",
				}},
			},
		},
	}
	task := TaskRecord{
		ID:          "task-current",
		MissionID:   mission.ID,
		PlanVersion: 1,
		Title:       "实现直接 CLI Adapter",
		Objective:   "执行 Task 并返回结构化报告",
		Role:        "implementation",
	}

	prompt, err := PackageTaskPrompt(PromptContext{
		Mission:  mission,
		Plan:     version,
		Task:     task,
		Language: "zh-CN",
	})
	if err != nil {
		t.Fatalf("package task prompt: %v", err)
	}
	for _, required := range []string{
		"完成桌面端项目执行闭环",
		"实现直接 CLI Adapter",
		"执行 Task 并返回结构化报告",
		"默认中文",
		"运行集成测试",
		"测试报告",
		"implementation",
		"schema_version",
		"handoff_summary",
	} {
		if !strings.Contains(prompt, required) {
			t.Fatalf("prompt omitted %q:\n%s", required, prompt)
		}
	}
	if strings.Contains(prompt, "重做产品品牌") ||
		strings.Contains(prompt, "与当前执行无关") {
		t.Fatalf("prompt leaked unrelated Task context:\n%s", prompt)
	}
}

func TestDirectCLIRunStreamsProgressAndLeavesTaskForVerification(t *testing.T) {
	store, err := OpenStore(filepath.Join(t.TempDir(), "collie.db"))
	if err != nil {
		t.Fatalf("open store: %v", err)
	}
	defer store.Close()
	mission, err := store.CreateMissionDraft(MissionDraftInput{
		Title:                  "执行直接 CLI",
		Objective:              "收集统一进展与结构化报告",
		Scope:                  "单个实现任务",
		Constraints:            []string{"如实报告验证结果"},
		CompletionRequirements: []string{"执行报告可解析"},
	})
	if err != nil {
		t.Fatalf("create mission: %v", err)
	}
	proposal := oneTaskProposal(mission.CompletionRequirements[0].ID)
	if _, err := store.SavePlanDraft(mission.ID, "codex-default", proposal); err != nil {
		t.Fatalf("save plan: %v", err)
	}
	if _, err := store.PublishFirstPlanVersion(mission.ID); err != nil {
		t.Fatalf("publish plan: %v", err)
	}
	tasks, err := store.ListTasks(mission.ID)
	if err != nil {
		t.Fatalf("list tasks: %v", err)
	}
	taskID := tasks[0].ID

	var captured TaskExecutionRequest
	executor := TaskExecutorFunc(func(
		_ context.Context,
		request TaskExecutionRequest,
		observe func(RunObservation),
	) (TaskExecutionResult, error) {
		captured = request
		observe(RunObservation{
			Status:          "running",
			ProgressSummary: "正在实现",
			CurrentActivity: "运行目标测试",
		})
		return TaskExecutionResult{
			Status:    "completed",
			SessionID: "codex-session-1",
			RawReport: `{
				"schema_version":"1.0",
				"outcome":"completed",
				"summary":"实现已完成",
				"completed_work":["实现直接 CLI Adapter"],
				"remaining_work":[],
				"artifacts":[{"name":"实现代码","uri":"workspace://source"}],
				"verification_results":[{"name":"目标测试","status":"passed","details":"全部通过"}],
				"evidence":[{"kind":"test","uri":"test://target","summary":"目标测试通过"}],
				"issues":[],
				"deviations":[],
				"unresolved_questions":[],
				"next_steps":["进入 Collie 验证"],
				"handoff_summary":"实现完成，等待控制面验证"
			}`,
		}, nil
	})
	server := httptest.NewServer(
		NewServer(
			store,
			WithTaskExecutor(executor, filepath.Join(t.TempDir(), "workspaces")),
		).Handler(),
	)
	defer server.Close()

	response, err := http.Post(
		server.URL+"/api/tasks/"+taskID+"/runs",
		"application/json",
		bytes.NewBufferString(`{"runtime_id":"codex-default"}`),
	)
	if err != nil {
		t.Fatalf("start run: %v", err)
	}
	defer response.Body.Close()
	if response.StatusCode != http.StatusAccepted {
		t.Fatalf("start run status = %d, want 202", response.StatusCode)
	}
	var started RunRecord
	if err := json.NewDecoder(response.Body).Decode(&started); err != nil {
		t.Fatalf("decode started run: %v", err)
	}

	var state ExecutionState
	deadline := time.Now().Add(3 * time.Second)
	for {
		getJSON(t, server.URL+"/api/missions/"+mission.ID+"/execution-state", &state)
		if len(state.Runs) == 1 && state.Runs[0].Status == "succeeded" {
			break
		}
		if time.Now().After(deadline) {
			t.Fatalf("run did not finish: %#v", state)
		}
		time.Sleep(10 * time.Millisecond)
	}
	if len(state.Tasks) != 1 || state.Tasks[0].Status != "verifying" {
		t.Fatalf("successful Run bypassed Task verification: %#v", state.Tasks)
	}
	run := state.Runs[0]
	if run.ID != started.ID ||
		run.SessionID != "codex-session-1" ||
		run.ProgressSummary != "正在实现" ||
		run.CurrentActivity != "运行目标测试" ||
		run.Report == nil ||
		run.Report.SchemaVersion != "1.0" {
		t.Fatalf("completed run = %#v", run)
	}
	if captured.Task.ID != taskID ||
		captured.RuntimeID != "codex-default" ||
		!strings.Contains(captured.Prompt, "收集统一进展与结构化报告") {
		t.Fatalf("task execution request = %#v", captured)
	}
	if info, err := os.Stat(captured.Workspace); err != nil || !info.IsDir() {
		t.Fatalf("task workspace %q is unavailable: %v", captured.Workspace, err)
	}
}

func oneTaskProposal(requirementID string) PlanProposal {
	return PlanProposal{
		Summary: "执行一个任务",
		Stages: []PlanStage{{
			ID:        "stage-1",
			Title:     "实现",
			Objective: "完成实现",
			Tasks: []PlanTask{{
				ID:        "task-1",
				Title:     "实现直接 CLI Adapter",
				Objective: "执行任务并返回报告",
				Role:      "implementation",
				DependsOn: []string{},
			}},
		}},
		AcceptancePlan: AcceptancePlan{
			Checks: []AcceptanceCheck{{
				RequirementID:      requirementID,
				VerificationMethod: "运行目标测试",
				RequiredEvidence:   "测试报告",
			}},
			Gates: []MilestoneGate{{
				ID:           "gate-final",
				Title:        "最终验收",
				AfterStageID: "stage-1",
				Approver:     "目标负责人",
				Final:        true,
			}},
		},
	}
}

func TestSuccessfulCLIWithoutStructuredReportLeavesTaskEvidenceInsufficient(t *testing.T) {
	store, err := OpenStore(filepath.Join(t.TempDir(), "collie.db"))
	if err != nil {
		t.Fatalf("open store: %v", err)
	}
	defer store.Close()
	mission, err := store.CreateMissionDraft(MissionDraftInput{
		Title:                  "缺少报告",
		Objective:              "不能把自然语言自述当成完成",
		Scope:                  "直接 CLI",
		CompletionRequirements: []string{"必须提供结构化报告"},
	})
	if err != nil {
		t.Fatalf("create mission: %v", err)
	}
	if _, err := store.SavePlanDraft(
		mission.ID,
		"claude-default",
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
	task, err := store.GetTask(tasks[0].ID)
	if err != nil {
		t.Fatalf("get task: %v", err)
	}
	run, err := store.StartRun(task, "claude-default", t.TempDir())
	if err != nil {
		t.Fatalf("start run: %v", err)
	}
	if err := store.FinishRun(run, TaskExecutionResult{
		Status:    "completed",
		SessionID: "claude-session",
		RawReport: "我已经全部完成。",
	}, nil); err != nil {
		t.Fatalf("finish run: %v", err)
	}

	state, err := store.GetExecutionState(mission.ID)
	if err != nil {
		t.Fatalf("get execution state: %v", err)
	}
	if state.Runs[0].Status != "succeeded" ||
		state.Runs[0].Report != nil ||
		state.Tasks[0].Status != "evidence_insufficient" ||
		len(state.Interventions) != 1 ||
		state.Interventions[0].Kind != "report_missing" {
		t.Fatalf("missing report was treated as completion: %#v", state)
	}
}

func TestPublishingPlanMaterializesTasksWithDependencies(t *testing.T) {
	store, err := OpenStore(filepath.Join(t.TempDir(), "collie.db"))
	if err != nil {
		t.Fatalf("open store: %v", err)
	}
	defer store.Close()
	mission, err := store.CreateMissionDraft(MissionDraftInput{
		Title:                  "执行计划",
		Objective:              "按依赖执行两个任务",
		Scope:                  "直接 CLI",
		CompletionRequirements: []string{"两个任务均产生报告"},
	})
	if err != nil {
		t.Fatalf("create mission: %v", err)
	}
	proposal := PlanProposal{
		Summary: "串行执行",
		Stages: []PlanStage{{
			ID:        "stage-1",
			Title:     "实现",
			Objective: "完成执行",
			Tasks: []PlanTask{
				{
					ID:        "task-first",
					Title:     "先执行",
					Objective: "生成基础结果",
					Role:      "implementation",
					DependsOn: []string{},
				},
				{
					ID:        "task-second",
					Title:     "后执行",
					Objective: "验证基础结果",
					Role:      "verification",
					DependsOn: []string{"task-first"},
				},
			},
		}},
		AcceptancePlan: AcceptancePlan{
			Checks: []AcceptanceCheck{{
				RequirementID:      mission.CompletionRequirements[0].ID,
				VerificationMethod: "检查报告",
				RequiredEvidence:   "执行报告",
			}},
			Gates: []MilestoneGate{{
				ID:           "gate-final",
				Title:        "最终验收",
				AfterStageID: "stage-1",
				Approver:     "负责人",
				Final:        true,
			}},
		},
	}
	if _, err := store.SavePlanDraft(mission.ID, "codex-default", proposal); err != nil {
		t.Fatalf("save plan: %v", err)
	}
	version, err := store.PublishFirstPlanVersion(mission.ID)
	if err != nil {
		t.Fatalf("publish plan: %v", err)
	}

	tasks, err := store.ListTasks(mission.ID)
	if err != nil {
		t.Fatalf("list tasks: %v", err)
	}
	if len(tasks) != 2 {
		t.Fatalf("task count = %d, want 2", len(tasks))
	}
	if tasks[0].ID != materializedTaskID(version.ID, "task-first") ||
		tasks[0].Status != "ready" ||
		tasks[0].PlanID != version.ID ||
		tasks[0].PlanVersion != 1 {
		t.Fatalf("first task = %#v", tasks[0])
	}
	if tasks[1].ID != materializedTaskID(version.ID, "task-second") ||
		tasks[1].Status != "waiting_dependency" ||
		len(tasks[1].DependsOn) != 1 ||
		tasks[1].DependsOn[0] != materializedTaskID(version.ID, "task-first") {
		t.Fatalf("second task = %#v", tasks[1])
	}
}

func TestTaskIdentityIsUniqueAcrossMissions(t *testing.T) {
	store, err := OpenStore(filepath.Join(t.TempDir(), "collie.db"))
	if err != nil {
		t.Fatalf("open store: %v", err)
	}
	defer store.Close()
	var taskIDs []string
	for _, title := range []string{"目标一", "目标二"} {
		mission, err := store.CreateMissionDraft(MissionDraftInput{
			Title:                  title,
			Objective:              "发布包含相同计划内 Task ID 的计划",
			Scope:                  "本地测试",
			CompletionRequirements: []string{"计划可发布"},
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
		taskIDs = append(taskIDs, tasks[0].ID)
	}
	if taskIDs[0] == taskIDs[1] {
		t.Fatalf("materialized Task IDs collided: %q", taskIDs[0])
	}
}

func TestRecoveryAPIResumesSessionWithUserInput(t *testing.T) {
	store, err := OpenStore(filepath.Join(t.TempDir(), "collie.db"))
	if err != nil {
		t.Fatalf("open store: %v", err)
	}
	defer store.Close()
	mission, task := createRunnableTask(t, store, "恢复 API")
	first, err := store.StartRunWithOptions(
		task,
		"claude-default",
		t.TempDir(),
		"sonnet",
		"high",
	)
	if err != nil {
		t.Fatalf("start first run: %v", err)
	}
	if err := store.FinishRun(first, TaskExecutionResult{
		Status:    "failed",
		SessionID: "session-to-resume",
		Error:     "需要补充输入",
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
		return TaskExecutionResult{
			Status: "completed", RawReport: validExecutionReport(),
		}, nil
	})
	server := httptest.NewServer(
		NewServer(store, WithTaskExecutor(executor, t.TempDir())).Handler(),
	)
	defer server.Close()
	response, err := http.Post(
		server.URL+"/api/runs/"+first.ID+"/recover",
		"application/json",
		bytes.NewBufferString(`{"mode":"resume","user_input":"目标平台是 Windows"}`),
	)
	if err != nil {
		t.Fatalf("recover run: %v", err)
	}
	defer response.Body.Close()
	if response.StatusCode != http.StatusAccepted {
		t.Fatalf("recover status = %d", response.StatusCode)
	}
	select {
	case request := <-captured:
		if request.ResumeSessionID != "session-to-resume" ||
			request.Model != "sonnet" ||
			request.ThinkingLevel != "high" ||
			!strings.Contains(request.Prompt, "目标平台是 Windows") {
			t.Fatalf("recovery request = %#v", request)
		}
	case <-time.After(time.Second):
		t.Fatal("recovery executor was not called")
	}
	state := waitForRunStatus(t, store, mission.ID, "succeeded")
	if len(state.Runs) != 2 || state.Runs[0].Status != "failed" {
		t.Fatalf("recovery history = %#v", state)
	}
}

func TestCancelAPIStopsActiveExecutor(t *testing.T) {
	store, err := OpenStore(filepath.Join(t.TempDir(), "collie.db"))
	if err != nil {
		t.Fatalf("open store: %v", err)
	}
	defer store.Close()
	mission, _ := createRunnableTask(t, store, "取消 API")
	executor := TaskExecutorFunc(func(
		ctx context.Context,
		_ TaskExecutionRequest,
		_ func(RunObservation),
	) (TaskExecutionResult, error) {
		<-ctx.Done()
		return TaskExecutionResult{}, ctx.Err()
	})
	server := httptest.NewServer(
		NewServer(store, WithTaskExecutor(executor, t.TempDir())).Handler(),
	)
	defer server.Close()
	state, err := store.GetExecutionState(mission.ID)
	if err != nil {
		t.Fatalf("get task: %v", err)
	}
	startResponse, err := http.Post(
		server.URL+"/api/tasks/"+state.Tasks[0].ID+"/runs",
		"application/json",
		bytes.NewBufferString(`{"runtime_id":"codex-default"}`),
	)
	if err != nil {
		t.Fatalf("start run: %v", err)
	}
	var run RunRecord
	if err := json.NewDecoder(startResponse.Body).Decode(&run); err != nil {
		t.Fatalf("decode run: %v", err)
	}
	startResponse.Body.Close()
	cancelResponse, err := http.Post(
		server.URL+"/api/runs/"+run.ID+"/cancel",
		"application/json",
		nil,
	)
	if err != nil {
		t.Fatalf("cancel run: %v", err)
	}
	cancelResponse.Body.Close()
	cancelled := waitForRunStatus(t, store, mission.ID, "cancelled")
	if cancelled.Tasks[0].Status != "cancelled" {
		t.Fatalf("cancelled state = %#v", cancelled)
	}
}

func waitForRunStatus(
	t *testing.T,
	store *Store,
	missionID string,
	status string,
) ExecutionState {
	t.Helper()
	deadline := time.Now().Add(2 * time.Second)
	for {
		state, err := store.GetExecutionState(missionID)
		if err != nil {
			t.Fatalf("get execution state: %v", err)
		}
		for _, run := range state.Runs {
			if run.Status == status {
				return state
			}
		}
		if time.Now().After(deadline) {
			t.Fatalf("run did not reach %s: %#v", status, state)
		}
		time.Sleep(10 * time.Millisecond)
	}
}
