package kernel

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"testing"
)

func TestDemoBootstrapRunsFullMissionAndCanReset(t *testing.T) {
	store, err := OpenStore(filepath.Join(t.TempDir(), "collie.db"))
	if err != nil {
		t.Fatalf("open store: %v", err)
	}
	defer store.Close()
	formal, err := store.CreateMissionDraft(MissionDraftInput{
		Title: "正式目标", Objective: "不得被演示重置删除",
		Scope: "正式数据", CompletionRequirements: []string{"保留"},
	})
	if err != nil {
		t.Fatalf("create formal mission: %v", err)
	}

	scenario, err := store.LoadDemoScenario()
	if err != nil {
		t.Fatalf("load demo: %v", err)
	}
	if scenario.Source != demoSource || scenario.Status != "awaiting_change_approval" ||
		len(scenario.Injections) != 7 {
		t.Fatalf("demo manifest = %#v", scenario)
	}
	mission, _ := store.GetMissionDraft(scenario.MissionID)
	execution, _ := store.GetExecutionState(scenario.MissionID)
	changes, _ := store.GetChangeState(scenario.MissionID)
	if mission.DataOrigin != "mock_bootstrap" || len(execution.Bindings) != 2 ||
		execution.Bindings[0].ExecutorType != "local_cli" ||
		execution.Bindings[1].ExecutorType != "multica_squad" ||
		len(execution.Interventions) != 1 ||
		len(changes.Proposals) != 1 ||
		changes.Proposals[0].ApprovalStatus != "proposed" {
		t.Fatalf("loaded demo mission=%#v execution=%#v changes=%#v",
			mission, execution, changes)
	}

	completed, err := store.RunDemoScenario(scenario.MissionID)
	if err != nil {
		t.Fatalf("run demo: %v", err)
	}
	mission, _ = store.GetMissionDraft(scenario.MissionID)
	plan, _ := store.GetPlanState(scenario.MissionID)
	acceptance, _ := store.GetAcceptanceState(scenario.MissionID)
	if completed.Status != "completed" || mission.Status != "completed" ||
		plan.CurrentVersion == nil || plan.CurrentVersion.Version != 2 ||
		len(acceptance.Decisions) != 1 || !acceptance.Decisions[0].Mock ||
		completed.Report == nil ||
		len(completed.Report.Executors) < 3 ||
		len(completed.Report.Evidence) < 2 ||
		len(completed.Report.PlanChanges) != 1 ||
		completed.Report.ApprovalMode != "mock" {
		t.Fatalf("completed demo=%#v mission=%#v plan=%#v acceptance=%#v",
			completed, mission, plan, acceptance)
	}

	if err := store.ResetDemoScenario(); err != nil {
		t.Fatalf("reset demo: %v", err)
	}
	missions, _ := store.ListMissionDrafts()
	if len(missions) != 1 || missions[0].ID != formal.ID ||
		missions[0].DataOrigin != "formal" {
		t.Fatalf("reset crossed formal data boundary: %#v", missions)
	}
}

func TestFormalMissionRejectsMockApproval(t *testing.T) {
	store, err := OpenStore(filepath.Join(t.TempDir(), "collie.db"))
	if err != nil {
		t.Fatalf("open store: %v", err)
	}
	defer store.Close()
	mission, task := createRunnableTask(t, store, "正式验收")
	if _, err := store.db.Exec(
		`UPDATE tasks SET status = 'verifying' WHERE id = ?`, task.ID,
	); err != nil {
		t.Fatalf("prepare task: %v", err)
	}
	if _, err := store.AddEvidence(EvidenceInput{
		MissionID: mission.ID, TaskID: task.ID,
		RequirementID: mission.CompletionRequirements[0].ID,
		SourceType:    "test_result", ExternalURI: "test://formal",
		Summary: "正式测试结果", ValidationStatus: "verified",
	}); err != nil {
		t.Fatalf("add evidence: %v", err)
	}
	acceptance, _ := store.GetAcceptanceState(mission.ID)
	if _, err := store.DecideGate(
		acceptance.Gates[0].ID,
		GateDecisionInput{
			Decision: "approved", Actor: "演示审批器", Mock: true,
		},
	); err == nil {
		t.Fatal("formal mission accepted mock approval")
	}
}

func TestDemoHTTPWorkflowSurvivesKernelRestart(t *testing.T) {
	databasePath := filepath.Join(t.TempDir(), "collie.db")
	firstStore, err := OpenStore(databasePath)
	if err != nil {
		t.Fatalf("open first store: %v", err)
	}
	firstServer := httptest.NewServer(NewServer(firstStore).Handler())
	response, err := http.Post(
		firstServer.URL+"/api/demo/bootstrap", "application/json", nil,
	)
	if err != nil {
		t.Fatalf("load demo over HTTP: %v", err)
	}
	var scenario DemoScenario
	if err := json.NewDecoder(response.Body).Decode(&scenario); err != nil {
		t.Fatalf("decode demo: %v", err)
	}
	response.Body.Close()
	if response.StatusCode != http.StatusCreated {
		t.Fatalf("load status = %d", response.StatusCode)
	}
	response, err = http.Post(
		firstServer.URL+"/api/demo/"+scenario.MissionID+"/run",
		"application/json", nil,
	)
	if err != nil {
		t.Fatalf("run demo over HTTP: %v", err)
	}
	response.Body.Close()
	if response.StatusCode != http.StatusOK {
		t.Fatalf("run status = %d", response.StatusCode)
	}
	firstServer.Close()
	if err := firstStore.Close(); err != nil {
		t.Fatalf("close first store: %v", err)
	}

	secondStore, err := OpenStore(databasePath)
	if err != nil {
		t.Fatalf("reopen store: %v", err)
	}
	defer secondStore.Close()
	secondServer := httptest.NewServer(NewServer(secondStore).Handler())
	defer secondServer.Close()
	var bootstrap Bootstrap
	getJSON(t, secondServer.URL+"/api/bootstrap", &bootstrap)
	if len(bootstrap.DemoScenarios) != 1 ||
		bootstrap.DemoScenarios[0].Status != "completed" ||
		len(bootstrap.CompletionReports) != 1 ||
		bootstrap.Missions[0].Status != "completed" {
		t.Fatalf("restored bootstrap = %#v", bootstrap)
	}
	request, _ := http.NewRequest(
		http.MethodDelete, secondServer.URL+"/api/demo/bootstrap", nil,
	)
	response, err = http.DefaultClient.Do(request)
	if err != nil {
		t.Fatalf("reset demo over HTTP: %v", err)
	}
	response.Body.Close()
	if response.StatusCode != http.StatusNoContent {
		t.Fatalf("reset status = %d", response.StatusCode)
	}
}
