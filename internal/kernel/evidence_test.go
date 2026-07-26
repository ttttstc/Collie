package kernel

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"testing"
)

func TestGitHubConnectorCollectsPRReviewPipelineAndTests(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(writer http.ResponseWriter, request *http.Request) {
		switch request.URL.Path {
		case "/repos/acme/collie/pulls/42":
			writeJSON(writer, http.StatusOK, map[string]any{
				"number": 42, "title": "交付功能", "state": "closed", "merged": true,
				"html_url": "https://github.com/acme/collie/pull/42",
				"head":     map[string]string{"sha": "abc123"},
			})
		case "/repos/acme/collie/pulls/42/reviews":
			writeJSON(writer, http.StatusOK, []map[string]any{{
				"id": 7, "state": "APPROVED", "html_url": "https://github.com/acme/collie/pull/42#review-7",
			}})
		case "/repos/acme/collie/commits/abc123/check-runs":
			writeJSON(writer, http.StatusOK, map[string]any{"check_runs": []map[string]any{{
				"id": 9, "name": "目标测试", "status": "completed", "conclusion": "success",
				"html_url": "https://github.com/acme/collie/actions/runs/9",
			}}})
		default:
			http.NotFound(writer, request)
		}
	}))
	defer server.Close()
	connector := NewGitHubConnector(server.URL, nil)
	drafts, err := connector.Collect(
		context.Background(),
		"https://github.com/acme/collie/pull/42",
		"token",
	)
	if err != nil {
		t.Fatalf("collect GitHub evidence: %v", err)
	}
	if len(drafts) != 4 {
		t.Fatalf("draft count = %d, want 4: %#v", len(drafts), drafts)
	}
	types := map[string]bool{}
	for _, draft := range drafts {
		types[draft.SourceType] = draft.ValidationStatus == "verified"
	}
	for _, sourceType := range []string{"github_pr", "github_review", "github_pipeline", "test_result"} {
		if !types[sourceType] {
			t.Fatalf("missing verified %s: %#v", sourceType, drafts)
		}
	}
}

func TestEvidenceOpensGateAndHumanDecisionControlsProgress(t *testing.T) {
	store, err := OpenStore(filepath.Join(t.TempDir(), "collie.db"))
	if err != nil {
		t.Fatalf("open store: %v", err)
	}
	defer store.Close()
	mission, task := createRunnableTask(t, store, "证据与里程碑")
	run, err := store.StartRun(task, "codex-default", t.TempDir())
	if err != nil {
		t.Fatalf("start run: %v", err)
	}
	if err := store.FinishRun(run, TaskExecutionResult{
		Status: "completed", RawReport: validExecutionReport(),
	}, nil); err != nil {
		t.Fatalf("finish run: %v", err)
	}
	evidence, err := store.AddEvidence(EvidenceInput{
		MissionID:        mission.ID,
		TaskID:           task.ID,
		RunID:            run.ID,
		RequirementID:    mission.CompletionRequirements[0].ID,
		SourceType:       "test_result",
		ExternalURI:      "test://target",
		Summary:          "目标测试通过",
		ValidationStatus: "verified",
	})
	if err != nil {
		t.Fatalf("add evidence: %v", err)
	}
	if evidence.ValidationStatus != "verified" {
		t.Fatalf("evidence = %#v", evidence)
	}
	acceptance, err := store.GetAcceptanceState(mission.ID)
	if err != nil {
		t.Fatalf("acceptance state: %v", err)
	}
	if len(acceptance.Requirements) != 1 ||
		!acceptance.Requirements[0].Satisfied ||
		len(acceptance.Gates) != 1 ||
		acceptance.Gates[0].Status != "awaiting_approval" {
		t.Fatalf("acceptance = %#v", acceptance)
	}
	if state, _ := store.GetExecutionState(mission.ID); state.Tasks[0].Status != "verifying" {
		t.Fatalf("gate did not pause Task: %#v", state.Tasks)
	}
	decision, err := store.DecideGate(
		acceptance.Gates[0].ID,
		GateDecisionInput{Decision: "conditional", Note: "补充发布说明", Actor: "目标负责人"},
	)
	if err != nil {
		t.Fatalf("decide gate: %v", err)
	}
	if decision.Decision != "conditional" {
		t.Fatalf("decision = %#v", decision)
	}
	acceptance, _ = store.GetAcceptanceState(mission.ID)
	state, _ := store.GetExecutionState(mission.ID)
	if acceptance.Gates[0].Status != "passed" ||
		state.Tasks[0].Status != "passed" {
		t.Fatalf("gate did not pass: acceptance=%#v tasks=%#v", acceptance, state.Tasks)
	}
}

func TestFinalGateCannotPassWithEvidenceGapAndRejectionIsAudited(t *testing.T) {
	store, err := OpenStore(filepath.Join(t.TempDir(), "collie.db"))
	if err != nil {
		t.Fatalf("open store: %v", err)
	}
	defer store.Close()
	mission, task := createRunnableTask(t, store, "最终门禁")
	if _, err := store.db.Exec(`UPDATE tasks SET status = 'verifying' WHERE id = ?`, task.ID); err != nil {
		t.Fatalf("prepare task: %v", err)
	}
	if err := store.RefreshMilestoneGates(mission.ID); err != nil {
		t.Fatalf("refresh gates: %v", err)
	}
	acceptance, _ := store.GetAcceptanceState(mission.ID)
	if _, err := store.DecideGate(
		acceptance.Gates[0].ID,
		GateDecisionInput{Decision: "approved", Actor: "负责人"},
	); err == nil {
		t.Fatal("final gate passed without evidence")
	}
	if _, err := store.db.Exec(
		`UPDATE milestone_gates SET status = 'awaiting_approval' WHERE id = ?`,
		acceptance.Gates[0].ID,
	); err != nil {
		t.Fatalf("prepare rejected gate: %v", err)
	}
	if _, err := store.DecideGate(
		acceptance.Gates[0].ID,
		GateDecisionInput{Decision: "rejected", Note: "证据不可信", Actor: "负责人"},
	); err != nil {
		t.Fatalf("reject gate: %v", err)
	}
	acceptance, _ = store.GetAcceptanceState(mission.ID)
	if acceptance.Gates[0].Status != "rejected" ||
		len(acceptance.Decisions) != 1 ||
		acceptance.Decisions[0].Note != "证据不可信" {
		t.Fatalf("rejection audit = %#v", acceptance)
	}
}

func TestAcceptanceAPIImportsGitHubEvidence(t *testing.T) {
	store, err := OpenStore(filepath.Join(t.TempDir(), "collie.db"))
	if err != nil {
		t.Fatalf("open store: %v", err)
	}
	defer store.Close()
	mission, task := createRunnableTask(t, store, "导入 GitHub 证据")
	connector := GitHubConnectorFunc(func(
		context.Context,
		string,
		string,
	) ([]EvidenceDraft, error) {
		return []EvidenceDraft{{
			SourceType: "github_pr", ExternalURI: "https://github.com/acme/collie/pull/1",
			Summary: "PR 已合并", ValidationStatus: "verified", Snapshot: json.RawMessage(`{"merged":true}`),
		}}, nil
	})
	server := httptest.NewServer(
		NewServer(store, WithGitHubConnector(connector)).Handler(),
	)
	defer server.Close()
	response, err := http.Post(
		server.URL+"/api/missions/"+mission.ID+"/github-evidence",
		"application/json",
		bytes.NewBufferString(`{
			"task_id":"`+task.ID+`",
			"requirement_id":"`+mission.CompletionRequirements[0].ID+`",
			"pull_request_url":"https://github.com/acme/collie/pull/1"
		}`),
	)
	if err != nil {
		t.Fatalf("import evidence: %v", err)
	}
	defer response.Body.Close()
	if response.StatusCode != http.StatusCreated {
		t.Fatalf("status = %d", response.StatusCode)
	}
	var evidence []EvidenceReference
	if err := json.NewDecoder(response.Body).Decode(&evidence); err != nil {
		t.Fatalf("decode evidence: %v", err)
	}
	if len(evidence) != 1 || evidence[0].RequirementID == "" {
		t.Fatalf("evidence = %#v", evidence)
	}
}
