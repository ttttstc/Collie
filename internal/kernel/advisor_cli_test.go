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
	if os.Getenv("COLLIE_FAKE_KERNEL_ADVISOR") == "claude-plan" {
		runFakeAdvisorClaude()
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
