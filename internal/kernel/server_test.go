package kernel

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"testing"
)

func TestAdvisorGeneratesStructuredPlanDraftForMission(t *testing.T) {
	store, err := OpenStore(filepath.Join(t.TempDir(), "collie.db"))
	if err != nil {
		t.Fatalf("open store: %v", err)
	}
	defer store.Close()

	var captured AdvisorRequest
	advisor := AdvisorGeneratorFunc(func(_ context.Context, request AdvisorRequest) (string, error) {
		captured = request
		requirements := request.Mission.CompletionRequirements
		return fmt.Sprintf(`{
			"summary":"先建立骨架，再验证恢复",
			"stages":[{
				"id":"stage-foundation",
				"title":"基础实现",
				"objective":"建立可恢复的桌面端",
				"tasks":[{
					"id":"task-shell",
					"title":"实现桌面骨架",
					"objective":"连接本地内核",
					"role":"implementation",
					"depends_on":[]
				}]
			}],
			"acceptance_plan":{
				"checks":[
					{"requirement_id":%q,"verification_method":"重启应用","required_evidence":"恢复截图"},
					{"requirement_id":%q,"verification_method":"人工验收","required_evidence":"验收决定"}
				],
				"gates":[{
					"id":"gate-final",
					"title":"最终验收",
					"after_stage_id":"stage-foundation",
					"approver":"Mission 负责人",
					"final":true
				}]
			}
		}`, requirements[0].ID, requirements[1].ID), nil
	})
	server := httptest.NewServer(
		NewServer(store, WithAdvisorGenerator(advisor)).Handler(),
	)
	defer server.Close()
	mission := createMission(t, server.URL, `{
		"title":"发布 Collie MVP",
		"objective":"完成桌面端项目执行闭环",
		"scope":"本地单用户桌面端",
		"constraints":["默认中文"],
		"completion_requirements":["重启后恢复目标","最终人工验收通过"]
	}`)

	response, err := http.Post(
		server.URL+"/api/missions/"+mission.ID+"/plan-draft/generate",
		"application/json",
		bytes.NewBufferString(`{"runtime_id":"codex-default"}`),
	)
	if err != nil {
		t.Fatalf("generate plan draft: %v", err)
	}
	defer response.Body.Close()
	if response.StatusCode != http.StatusCreated {
		t.Fatalf("generate plan draft status = %d, want 201", response.StatusCode)
	}
	var draft PlanDraft
	if err := json.NewDecoder(response.Body).Decode(&draft); err != nil {
		t.Fatalf("decode plan draft: %v", err)
	}
	if draft.Status != "proposed" || draft.AdvisorRuntimeID != "codex-default" {
		t.Fatalf("plan draft identity = %#v", draft)
	}
	if len(draft.Proposal.Stages) != 1 ||
		len(draft.Proposal.Stages[0].Tasks) != 1 ||
		len(draft.Proposal.AcceptancePlan.Checks) != 2 ||
		len(draft.Proposal.AcceptancePlan.Gates) != 1 ||
		!draft.Proposal.AcceptancePlan.Gates[0].Final {
		t.Fatalf("plan draft structure = %#v", draft.Proposal)
	}
	if captured.RuntimeID != "codex-default" ||
		!strings.Contains(captured.Prompt, "完成桌面端项目执行闭环") ||
		!strings.Contains(captured.Prompt, "最终人工验收通过") ||
		!strings.Contains(captured.Prompt, "无权发布计划") {
		t.Fatalf("advisor request omitted required context or authority: %#v", captured)
	}
	var restoredMission MissionDraft
	getJSON(t, server.URL+"/api/missions/"+mission.ID, &restoredMission)
	if restoredMission.AdvisorRuntimeID != "codex-default" {
		t.Fatalf("mission advisor override = %q", restoredMission.AdvisorRuntimeID)
	}
}

func TestAdvisorPlanCannotOmitCompletionRequirementOrFinalGate(t *testing.T) {
	store, err := OpenStore(filepath.Join(t.TempDir(), "collie.db"))
	if err != nil {
		t.Fatalf("open store: %v", err)
	}
	defer store.Close()
	advisor := AdvisorGeneratorFunc(func(_ context.Context, _ AdvisorRequest) (string, error) {
		return `{
			"summary":"不完整方案",
			"stages":[{
				"id":"stage-1",
				"title":"实现",
				"objective":"实现功能",
				"tasks":[{
					"id":"task-1",
					"title":"实现",
					"objective":"完成实现",
					"role":"implementation",
					"depends_on":[]
				}]
			}],
			"acceptance_plan":{"checks":[],"gates":[]}
		}`, nil
	})
	server := httptest.NewServer(
		NewServer(store, WithAdvisorGenerator(advisor)).Handler(),
	)
	defer server.Close()
	mission := createMission(t, server.URL, `{
		"title":"保护验收",
		"objective":"不得遗漏完成要求",
		"scope":"计划生成",
		"constraints":[],
		"completion_requirements":["必须通过最终验收"]
	}`)

	response, err := http.Post(
		server.URL+"/api/missions/"+mission.ID+"/plan-draft/generate",
		"application/json",
		bytes.NewBufferString(`{"runtime_id":"codex-default"}`),
	)
	if err != nil {
		t.Fatalf("generate incomplete plan: %v", err)
	}
	response.Body.Close()
	if response.StatusCode != http.StatusUnprocessableEntity {
		t.Fatalf("incomplete plan status = %d, want 422", response.StatusCode)
	}
	var state PlanState
	getJSON(t, server.URL+"/api/missions/"+mission.ID+"/plan-state", &state)
	if state.Draft != nil || state.CurrentVersion != nil {
		t.Fatalf("invalid advisor plan affected authoritative state: %#v", state)
	}
}

func TestUserEditsAndPublishesImmutableFirstPlanVersion(t *testing.T) {
	store, err := OpenStore(filepath.Join(t.TempDir(), "collie.db"))
	if err != nil {
		t.Fatalf("open store: %v", err)
	}
	defer store.Close()
	var rawProposal string
	advisor := AdvisorGeneratorFunc(func(_ context.Context, _ AdvisorRequest) (string, error) {
		return rawProposal, nil
	})
	server := httptest.NewServer(
		NewServer(store, WithAdvisorGenerator(advisor)).Handler(),
	)
	defer server.Close()
	mission := createMission(t, server.URL, `{
		"title":"发布 MVP",
		"objective":"完成可用版本",
		"scope":"桌面端",
		"constraints":["保持简单"],
		"completion_requirements":["完整链路通过"]
	}`)
	requirementID := mission.CompletionRequirements[0].ID
	rawProposal = fmt.Sprintf(`{
		"summary":"初始方案",
		"stages":[{
			"id":"stage-1",
			"title":"实现",
			"objective":"完成实现",
			"tasks":[{
				"id":"task-1",
				"title":"实现功能",
				"objective":"完成核心功能",
				"role":"implementation",
				"depends_on":[]
			}]
		}],
		"acceptance_plan":{
			"checks":[{
				"requirement_id":%q,
				"verification_method":"运行端到端测试",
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
	generateResponse, err := http.Post(
		server.URL+"/api/missions/"+mission.ID+"/plan-draft/generate",
		"application/json",
		bytes.NewBufferString(`{"runtime_id":"claude-default"}`),
	)
	if err != nil {
		t.Fatalf("generate plan: %v", err)
	}
	generateResponse.Body.Close()
	if generateResponse.StatusCode != http.StatusCreated {
		t.Fatalf("generate plan status = %d", generateResponse.StatusCode)
	}

	editedProposal := strings.Replace(rawProposal, "初始方案", "用户确认前修改的方案", 1)
	updateRequest, err := http.NewRequest(
		http.MethodPut,
		server.URL+"/api/missions/"+mission.ID+"/plan-draft",
		bytes.NewBufferString(editedProposal),
	)
	if err != nil {
		t.Fatalf("create plan update request: %v", err)
	}
	updateRequest.Header.Set("Content-Type", "application/json")
	updateResponse, err := http.DefaultClient.Do(updateRequest)
	if err != nil {
		t.Fatalf("update plan: %v", err)
	}
	updateResponse.Body.Close()
	if updateResponse.StatusCode != http.StatusOK {
		t.Fatalf("update plan status = %d, want 200", updateResponse.StatusCode)
	}

	var beforeConfirm PlanState
	getJSON(t, server.URL+"/api/missions/"+mission.ID+"/plan-state", &beforeConfirm)
	if beforeConfirm.CurrentVersion != nil {
		t.Fatalf("unconfirmed draft became effective: %#v", beforeConfirm.CurrentVersion)
	}

	confirmResponse, err := http.Post(
		server.URL+"/api/missions/"+mission.ID+"/plan-draft/confirm",
		"application/json",
		nil,
	)
	if err != nil {
		t.Fatalf("confirm plan: %v", err)
	}
	defer confirmResponse.Body.Close()
	if confirmResponse.StatusCode != http.StatusCreated {
		t.Fatalf("confirm plan status = %d, want 201", confirmResponse.StatusCode)
	}
	var version PlanVersion
	if err := json.NewDecoder(confirmResponse.Body).Decode(&version); err != nil {
		t.Fatalf("decode plan version: %v", err)
	}
	if version.Version != 1 ||
		version.Status != "published" ||
		version.Proposal.Summary != "用户确认前修改的方案" {
		t.Fatalf("published plan version = %#v", version)
	}

	secondConfirm, err := http.Post(
		server.URL+"/api/missions/"+mission.ID+"/plan-draft/confirm",
		"application/json",
		nil,
	)
	if err != nil {
		t.Fatalf("confirm plan again: %v", err)
	}
	secondConfirm.Body.Close()
	if secondConfirm.StatusCode != http.StatusConflict {
		t.Fatalf("second confirm status = %d, want 409", secondConfirm.StatusCode)
	}

	var afterConfirm PlanState
	getJSON(t, server.URL+"/api/missions/"+mission.ID+"/plan-state", &afterConfirm)
	if afterConfirm.CurrentVersion == nil ||
		afterConfirm.CurrentVersion.ID != version.ID ||
		afterConfirm.CurrentVersion.Proposal.Summary != "用户确认前修改的方案" {
		t.Fatalf("published version changed after second confirmation: %#v", afterConfirm)
	}
}

func TestPublishedPlanVersionSurvivesKernelRestart(t *testing.T) {
	databasePath := filepath.Join(t.TempDir(), "collie.db")
	firstStore, err := OpenStore(databasePath)
	if err != nil {
		t.Fatalf("open first store: %v", err)
	}
	mission, err := firstStore.CreateMissionDraft(MissionDraftInput{
		Title:                  "恢复计划版本",
		Objective:              "重启后保留权威计划",
		Scope:                  "本地内核",
		CompletionRequirements: []string{"计划版本保持不变"},
	})
	if err != nil {
		t.Fatalf("create mission: %v", err)
	}
	proposal := PlanProposal{
		Summary: "可恢复方案",
		Stages: []PlanStage{{
			ID:        "stage-1",
			Title:     "实现",
			Objective: "完成实现",
			Tasks: []PlanTask{{
				ID:        "task-1",
				Title:     "实现恢复",
				Objective: "保存计划版本",
				Role:      "implementation",
				DependsOn: []string{},
			}},
		}},
		AcceptancePlan: AcceptancePlan{
			Checks: []AcceptanceCheck{{
				RequirementID:      mission.CompletionRequirements[0].ID,
				VerificationMethod: "重启内核",
				RequiredEvidence:   "恢复结果",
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
	if _, err := firstStore.SavePlanDraft(mission.ID, "codex-default", proposal); err != nil {
		t.Fatalf("save plan draft: %v", err)
	}
	published, err := firstStore.PublishFirstPlanVersion(mission.ID)
	if err != nil {
		t.Fatalf("publish plan: %v", err)
	}
	if err := firstStore.Close(); err != nil {
		t.Fatalf("close first store: %v", err)
	}

	secondStore, err := OpenStore(databasePath)
	if err != nil {
		t.Fatalf("open second store: %v", err)
	}
	defer secondStore.Close()
	state, err := secondStore.GetPlanState(mission.ID)
	if err != nil {
		t.Fatalf("restore plan state: %v", err)
	}
	if state.CurrentVersion == nil ||
		state.CurrentVersion.ID != published.ID ||
		state.CurrentVersion.Version != 1 ||
		state.CurrentVersion.Proposal.Summary != "可恢复方案" {
		t.Fatalf("restored plan version = %#v", state.CurrentVersion)
	}
	restoredMission, err := secondStore.GetMissionDraft(mission.ID)
	if err != nil {
		t.Fatalf("restore mission: %v", err)
	}
	if restoredMission.Status != "planned" ||
		restoredMission.AdvisorRuntimeID != "codex-default" {
		t.Fatalf("restored planned mission = %#v", restoredMission)
	}
}

func TestUserCanCreateAndReadMissionDraft(t *testing.T) {
	store, err := OpenStore(filepath.Join(t.TempDir(), "collie.db"))
	if err != nil {
		t.Fatalf("open store: %v", err)
	}
	defer store.Close()
	server := httptest.NewServer(NewServer(store).Handler())
	defer server.Close()

	create := bytes.NewBufferString(`{
		"title":"发布 Collie MVP",
		"objective":"完成可验收的桌面端项目执行链路",
		"scope":"桌面端与本地 Kernel",
		"constraints":["默认中文","正式验收不得自动通过"],
		"completion_requirements":["重启后恢复目标","最终验收通过"]
	}`)
	response, err := http.Post(server.URL+"/api/missions", "application/json", create)
	if err != nil {
		t.Fatalf("create mission: %v", err)
	}
	defer response.Body.Close()
	if response.StatusCode != http.StatusCreated {
		t.Fatalf("create mission status = %d, want 201", response.StatusCode)
	}
	var created MissionDraft
	if err := json.NewDecoder(response.Body).Decode(&created); err != nil {
		t.Fatalf("decode created mission: %v", err)
	}
	if created.ID == "" || created.Status != "draft" {
		t.Fatalf("created mission identity/status = %#v", created)
	}

	var missions []MissionDraft
	getJSON(t, server.URL+"/api/missions", &missions)
	if len(missions) != 1 {
		t.Fatalf("mission count = %d, want 1", len(missions))
	}
	mission := missions[0]
	if mission.Title != "发布 Collie MVP" ||
		mission.Objective != "完成可验收的桌面端项目执行链路" ||
		mission.Scope != "桌面端与本地 Kernel" {
		t.Fatalf("mission content = %#v", mission)
	}
	if len(mission.Constraints) != 2 || len(mission.CompletionRequirements) != 2 {
		t.Fatalf("mission details = %#v", mission)
	}
	if mission.CompletionRequirements[0].ID == "" {
		t.Fatal("completion requirement has no stable identity")
	}
}

func TestUserCanEditMissionDraft(t *testing.T) {
	store, err := OpenStore(filepath.Join(t.TempDir(), "collie.db"))
	if err != nil {
		t.Fatalf("open store: %v", err)
	}
	defer store.Close()
	server := httptest.NewServer(NewServer(store).Handler())
	defer server.Close()

	created := createMission(t, server.URL, `{
		"title":"旧标题",
		"objective":"旧目标",
		"scope":"旧范围",
		"constraints":[],
		"completion_requirements":["旧完成要求"]
	}`)
	update := bytes.NewBufferString(`{
		"title":"交付桌面端 MVP",
		"objective":"完整跑通项目执行链路",
		"scope":"首个本地单用户版本",
		"constraints":["默认中文"],
		"completion_requirements":["重启后恢复 Mission","完成最终验收"]
	}`)
	request, err := http.NewRequest(http.MethodPut, server.URL+"/api/missions/"+created.ID, update)
	if err != nil {
		t.Fatalf("create update request: %v", err)
	}
	request.Header.Set("Content-Type", "application/json")
	response, err := http.DefaultClient.Do(request)
	if err != nil {
		t.Fatalf("update mission: %v", err)
	}
	response.Body.Close()
	if response.StatusCode != http.StatusOK {
		t.Fatalf("update mission status = %d, want 200", response.StatusCode)
	}

	var mission MissionDraft
	getJSON(t, server.URL+"/api/missions/"+created.ID, &mission)
	if mission.Title != "交付桌面端 MVP" ||
		mission.Objective != "完整跑通项目执行链路" ||
		mission.Scope != "首个本地单用户版本" {
		t.Fatalf("updated mission content = %#v", mission)
	}
	if len(mission.Constraints) != 1 || len(mission.CompletionRequirements) != 2 {
		t.Fatalf("updated mission details = %#v", mission)
	}
	if mission.UpdatedAt == created.UpdatedAt {
		t.Fatal("updated mission retained old update time")
	}
}

func TestMissionDraftAndEventLedgerSurviveKernelRestart(t *testing.T) {
	databasePath := filepath.Join(t.TempDir(), "collie.db")
	firstStore, err := OpenStore(databasePath)
	if err != nil {
		t.Fatalf("open first store: %v", err)
	}
	firstServer := httptest.NewServer(NewServer(firstStore).Handler())

	created := createMission(t, firstServer.URL, `{
		"title":"恢复 Mission 草稿",
		"objective":"验证权威状态恢复",
		"scope":"Mission 草稿与事件",
		"constraints":["不得丢失历史"],
		"completion_requirements":["重启后内容一致"]
	}`)
	update := bytes.NewBufferString(`{
		"title":"恢复已编辑的 Mission 草稿",
		"objective":"验证权威状态和关键变化恢复",
		"scope":"Mission 草稿与只追加事件",
		"constraints":["不得丢失历史"],
		"completion_requirements":["重启后内容一致"]
	}`)
	request, err := http.NewRequest(
		http.MethodPut,
		firstServer.URL+"/api/missions/"+created.ID,
		update,
	)
	if err != nil {
		t.Fatalf("create update request: %v", err)
	}
	request.Header.Set("Content-Type", "application/json")
	response, err := http.DefaultClient.Do(request)
	if err != nil {
		t.Fatalf("update mission: %v", err)
	}
	response.Body.Close()
	if response.StatusCode != http.StatusOK {
		t.Fatalf("update mission status = %d, want 200", response.StatusCode)
	}
	firstServer.Close()
	if err := firstStore.Close(); err != nil {
		t.Fatalf("close first store: %v", err)
	}

	secondStore, err := OpenStore(databasePath)
	if err != nil {
		t.Fatalf("open second store: %v", err)
	}
	defer secondStore.Close()
	secondServer := httptest.NewServer(NewServer(secondStore).Handler())
	defer secondServer.Close()

	var bootstrap Bootstrap
	getJSON(t, secondServer.URL+"/api/bootstrap", &bootstrap)
	if len(bootstrap.Missions) != 1 {
		t.Fatalf("restored mission count = %d, want 1", len(bootstrap.Missions))
	}
	if bootstrap.Missions[0].Title != "恢复已编辑的 Mission 草稿" {
		t.Fatalf("restored mission title = %q", bootstrap.Missions[0].Title)
	}
	var events []MissionEvent
	getJSON(t, secondServer.URL+"/api/missions/"+created.ID+"/events", &events)
	if len(events) != 2 {
		t.Fatalf("event count = %d, want 2", len(events))
	}
	if events[0].Type != "mission.created" || events[1].Type != "mission.updated" {
		t.Fatalf("event types = %#v", events)
	}
	for _, event := range events {
		if event.ID == "" || event.MissionID != created.ID || event.OccurredAt == "" {
			t.Fatalf("incomplete mission event = %#v", event)
		}
	}
}

func TestHealthAndSettingsSurviveKernelRestart(t *testing.T) {
	databasePath := filepath.Join(t.TempDir(), "collie.db")

	firstStore, err := OpenStore(databasePath)
	if err != nil {
		t.Fatalf("open first store: %v", err)
	}
	firstServer := httptest.NewServer(NewServer(firstStore).Handler())

	var health Health
	getJSON(t, firstServer.URL+"/health", &health)
	if health.Status != "running" {
		t.Fatalf("health status = %q, want running", health.Status)
	}

	update := bytes.NewBufferString(
		`{"language":"en","stop_kernel_on_exit":true,"default_advisor_runtime_id":"claude-default"}`,
	)
	request, err := http.NewRequest(http.MethodPut, firstServer.URL+"/api/settings", update)
	if err != nil {
		t.Fatalf("create settings request: %v", err)
	}
	request.Header.Set("Content-Type", "application/json")
	response, err := http.DefaultClient.Do(request)
	if err != nil {
		t.Fatalf("update settings: %v", err)
	}
	response.Body.Close()
	if response.StatusCode != http.StatusOK {
		t.Fatalf("update settings status = %d, want 200", response.StatusCode)
	}

	firstServer.Close()
	if err := firstStore.Close(); err != nil {
		t.Fatalf("close first store: %v", err)
	}

	secondStore, err := OpenStore(databasePath)
	if err != nil {
		t.Fatalf("open second store: %v", err)
	}
	defer secondStore.Close()
	secondServer := httptest.NewServer(NewServer(secondStore).Handler())
	defer secondServer.Close()

	var bootstrap Bootstrap
	getJSON(t, secondServer.URL+"/api/bootstrap", &bootstrap)
	if bootstrap.Settings.Language != "en" ||
		!bootstrap.Settings.StopKernelOnExit ||
		bootstrap.Settings.DefaultAdvisorRuntimeID != "claude-default" {
		t.Fatalf("settings did not survive restart: %+v", bootstrap.Settings)
	}
	if bootstrap.Kernel.LaunchCount != 2 {
		t.Fatalf("launch count = %d, want 2", bootstrap.Kernel.LaunchCount)
	}
}

func createMission(t *testing.T, serverURL, body string) MissionDraft {
	t.Helper()
	response, err := http.Post(
		serverURL+"/api/missions",
		"application/json",
		bytes.NewBufferString(body),
	)
	if err != nil {
		t.Fatalf("create mission: %v", err)
	}
	defer response.Body.Close()
	if response.StatusCode != http.StatusCreated {
		t.Fatalf("create mission status = %d, want 201", response.StatusCode)
	}
	var mission MissionDraft
	if err := json.NewDecoder(response.Body).Decode(&mission); err != nil {
		t.Fatalf("decode created mission: %v", err)
	}
	return mission
}

func getJSON(t *testing.T, url string, target any) {
	t.Helper()
	response, err := http.Get(url)
	if err != nil {
		t.Fatalf("GET %s: %v", url, err)
	}
	defer response.Body.Close()
	if response.StatusCode != http.StatusOK {
		t.Fatalf("GET %s status = %d, want 200", url, response.StatusCode)
	}
	if err := json.NewDecoder(response.Body).Decode(target); err != nil {
		t.Fatalf("decode %s: %v", url, err)
	}
}
