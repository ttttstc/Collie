package kernel

import (
	"bufio"
	"context"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"testing"
)

func TestMain(m *testing.M) {
	switch os.Getenv("COLLIE_FAKE_KERNEL_ADVISOR") {
	case "claude-plan":
		runFakeAdvisorClaude()
		os.Exit(0)
	case "claude-task":
		runFakeTaskClaude()
		os.Exit(0)
	}
	os.Exit(m.Run())
}

func TestLocalCLIAdvisorUsesConfiguredClaudeRuntime(t *testing.T) {
	store, err := OpenStore(filepath.Join(t.TempDir(), "collie.db"))
	if err != nil {
		t.Fatalf("open store: %v", err)
	}
	defer store.Close()
	executable, err := os.Executable()
	if err != nil {
		t.Fatalf("locate test executable: %v", err)
	}
	if _, err := store.db.Exec(
		`UPDATE runtime_profiles
		 SET command_name = 'kernel-test', path_override = ?
		 WHERE id = 'claude-default'`,
		executable,
	); err != nil {
		t.Fatalf("configure fake advisor runtime: %v", err)
	}
	mission, err := store.CreateMissionDraft(MissionDraftInput{
		Title:                  "测试参谋",
		Objective:              "生成结构化计划",
		Scope:                  "本地假 CLI",
		CompletionRequirements: []string{"计划覆盖完成要求"},
	})
	if err != nil {
		t.Fatalf("create mission: %v", err)
	}
	t.Setenv("COLLIE_FAKE_KERNEL_ADVISOR", "claude-plan")
	advisor := NewLocalCLIAdvisor(store, t.TempDir(), nil)
	raw, err := advisor.Generate(context.Background(), AdvisorRequest{
		Mission:   mission,
		RuntimeID: "claude-default",
		Prompt:    buildAdvisorPrompt(mission),
	})
	if err != nil {
		t.Fatalf("run fake Claude advisor: %v", err)
	}
	proposal, err := ParsePlanProposal(raw, mission)
	if err != nil {
		t.Fatalf("parse fake Claude advisor plan: %v", err)
	}
	if proposal.Summary != "假参谋计划" ||
		proposal.AcceptancePlan.Checks[0].RequirementID !=
			mission.CompletionRequirements[0].ID {
		t.Fatalf("fake advisor proposal = %#v", proposal)
	}
}

func runFakeAdvisorClaude() {
	scanner := bufio.NewScanner(os.Stdin)
	if !scanner.Scan() {
		return
	}
	requirementID := regexp.MustCompile(`requirement_[0-9a-f]+`).FindString(scanner.Text())
	result := fmt.Sprintf(`{
		"summary":"假参谋计划",
		"stages":[{
			"id":"stage-1",
			"title":"实现",
			"objective":"完成实现",
			"tasks":[{
				"id":"task-1",
				"title":"实现任务",
				"objective":"完成任务",
				"role":"implementation",
				"depends_on":[]
			}]
		}],
		"acceptance_plan":{
			"checks":[{
				"requirement_id":%q,
				"verification_method":"运行测试",
				"required_evidence":"测试报告"
			}],
			"gates":[{
				"id":"gate-final",
				"title":"最终验收",
				"after_stage_id":"stage-1",
				"approver":"负责人",
				"final":true
			}]
		}
	}`, requirementID)
	fmt.Println(`{"type":"system","subtype":"init","session_id":"advisor-session"}`)
	fmt.Printf(
		"{\"type\":\"result\",\"subtype\":\"success\",\"is_error\":false,\"session_id\":\"advisor-session\",\"result\":%q}\n",
		result,
	)
}

func TestLocalCLITaskExecutorUsesConfiguredClaudeRuntime(t *testing.T) {
	store, err := OpenStore(filepath.Join(t.TempDir(), "collie.db"))
	if err != nil {
		t.Fatalf("open store: %v", err)
	}
	defer store.Close()
	executable, err := os.Executable()
	if err != nil {
		t.Fatalf("locate test executable: %v", err)
	}
	if _, err := store.db.Exec(
		`UPDATE runtime_profiles
		 SET command_name = 'kernel-test', path_override = ?
		 WHERE id = 'claude-default'`,
		executable,
	); err != nil {
		t.Fatalf("configure fake task runtime: %v", err)
	}
	t.Setenv("COLLIE_FAKE_KERNEL_ADVISOR", "claude-task")
	var observations []RunObservation
	result, err := NewLocalCLITaskExecutor(store, nil).Execute(
		context.Background(),
		TaskExecutionRequest{
			RuntimeID: "claude-default",
			Prompt:    "执行已封装任务并返回结构化报告",
			Workspace: t.TempDir(),
		},
		func(observation RunObservation) {
			observations = append(observations, observation)
		},
	)
	if err != nil {
		t.Fatalf("run fake Claude task: %v", err)
	}
	report, err := ParseExecutionReport(result.RawReport)
	if err != nil {
		t.Fatalf("parse fake Claude task report: %v", err)
	}
	if result.Status != "completed" ||
		result.SessionID != "task-session" ||
		report.Summary != "假任务已完成" ||
		len(observations) == 0 {
		t.Fatalf("fake task result = %#v, observations = %#v", result, observations)
	}
}

func TestCLIObservationStatusNormalization(t *testing.T) {
	tests := map[string]string{
		"input_required": "waiting_input",
		"blocked":        "blocked",
		"disconnected":   "unknown",
		"working":        "running",
	}
	for input, want := range tests {
		if got := normalizeCLIObservationStatus(input); got != want {
			t.Fatalf("normalize %q = %q, want %q", input, got, want)
		}
	}
}

func runFakeTaskClaude() {
	scanner := bufio.NewScanner(os.Stdin)
	if !scanner.Scan() {
		return
	}
	result := `{
		"schema_version":"1.0",
		"outcome":"completed",
		"summary":"假任务已完成",
		"completed_work":["执行测试任务"],
		"remaining_work":[],
		"artifacts":[],
		"verification_results":[],
		"evidence":[],
		"issues":[],
		"deviations":[],
		"unresolved_questions":[],
		"next_steps":["等待验证"],
		"handoff_summary":"任务完成，等待控制面验证"
	}`
	fmt.Println(`{"type":"system","subtype":"init","session_id":"task-session"}`)
	fmt.Println(`{"type":"assistant","message":{"content":[{"type":"tool_use","name":"测试执行"}]}}`)
	fmt.Printf(
		"{\"type\":\"result\",\"subtype\":\"success\",\"is_error\":false,\"session_id\":\"task-session\",\"result\":%q}\n",
		result,
	)
}
