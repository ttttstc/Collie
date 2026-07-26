package kernel

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"testing"
)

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

	update := bytes.NewBufferString(`{"language":"en","stop_kernel_on_exit":true}`)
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
	if bootstrap.Settings.Language != "en" || !bootstrap.Settings.StopKernelOnExit {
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
