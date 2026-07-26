package kernel

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"testing"
)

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
