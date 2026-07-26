package localcli

import (
	"bufio"
	"context"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestMain(m *testing.M) {
	switch os.Getenv("COLLIE_FAKE_AGENT") {
	case "claude":
		runFakeClaude()
		os.Exit(0)
	case "codex":
		runFakeCodex()
		os.Exit(0)
	case "blocking":
		for {
			time.Sleep(time.Hour)
		}
	case "claude-args":
		runFakeClaudeArgs()
		os.Exit(0)
	}
	os.Exit(m.Run())
}

func TestClaudeSubmitStreamsProgressAndReturnsReport(t *testing.T) {
	host := newFakeHost(t, "claude", "claude")
	var events []Event

	report, err := host.Execute(context.Background(), Request{
		Prompt:    "完成任务并报告结果",
		Workspace: t.TempDir(),
		Timeout:   5 * time.Second,
	}, func(event Event) {
		events = append(events, event)
	})
	if err != nil {
		t.Fatalf("execute Claude: %v", err)
	}
	if report.Status != "completed" || report.Summary != "Claude 已完成" {
		t.Fatalf("unexpected report: %+v", report)
	}
	if report.SessionID != "claude-session" || report.ProgressEvents == 0 {
		t.Fatalf("missing session or progress: %+v", report)
	}
	if !containsContent(events, "Claude 正在执行") {
		t.Fatalf("expected streamed progress, got %+v", events)
	}
}

func TestCodexResumesSessionAndReturnsReport(t *testing.T) {
	host := newFakeHost(t, "codex", "codex")

	report, err := host.Execute(context.Background(), Request{
		Prompt:          "继续完成任务",
		Workspace:       t.TempDir(),
		ResumeSessionID: "codex-existing-session",
		Timeout:         5 * time.Second,
	}, nil)
	if err != nil {
		t.Fatalf("execute Codex: %v", err)
	}
	if report.Status != "completed" || report.Summary != "Codex 已恢复并完成" {
		t.Fatalf("unexpected report: %+v", report)
	}
	if report.SessionID != "codex-existing-session" {
		t.Fatalf("resume session was not retained: %+v", report)
	}
}

func TestCancellationStopsFakeCLI(t *testing.T) {
	host := newFakeHost(t, "claude", "blocking")
	ctx, cancel := context.WithCancel(context.Background())
	time.AfterFunc(100*time.Millisecond, cancel)

	report, err := host.Execute(ctx, Request{
		Prompt:    "等待取消",
		Workspace: t.TempDir(),
		Timeout:   5 * time.Second,
	}, nil)
	if err != nil {
		t.Fatalf("execute cancelled CLI: %v", err)
	}
	if report.Status != "aborted" && report.Status != "cancelled" {
		t.Fatalf("expected cancelled report, got %+v", report)
	}
}

func TestRejectsWorkspaceThatDoesNotExist(t *testing.T) {
	host := newFakeHost(t, "claude", "claude")
	_, err := host.Execute(context.Background(), Request{
		Prompt:    "不会执行",
		Workspace: t.TempDir() + "-missing",
	}, nil)
	if err == nil || !strings.Contains(err.Error(), "inspect workspace") {
		t.Fatalf("expected workspace error, got %v", err)
	}
}

func TestRegistrySelectsRuntimeAndSeparatesFixedFromCustomArgs(t *testing.T) {
	executable, err := os.Executable()
	if err != nil {
		t.Fatalf("locate test executable: %v", err)
	}
	registry, err := NewRegistry([]Profile{{
		ID:             "claude-wrapper",
		DisplayName:    "Claude 企业包装器",
		ProtocolFamily: "claude",
		CommandName:    "unused-because-path-is-pinned",
		PathOverride:   executable,
		FixedArgs:      []string{"--fixed-proof"},
		Enabled:        true,
	}})
	if err != nil {
		t.Fatalf("create registry: %v", err)
	}
	host, err := registry.Open("claude-wrapper", nil)
	if err != nil {
		t.Fatalf("open runtime: %v", err)
	}
	t.Setenv("COLLIE_FAKE_AGENT", "claude-args")

	report, err := host.Execute(context.Background(), Request{
		Prompt:     "验证参数分层",
		Workspace:  t.TempDir(),
		CustomArgs: []string{"--custom-proof"},
		Timeout:    5 * time.Second,
	}, nil)
	if err != nil {
		t.Fatalf("execute registered runtime: %v", err)
	}
	if report.Status != "completed" || report.Summary != "参数已分层" {
		t.Fatalf("unexpected report: %+v", report)
	}
}

func TestRegistryRejectsDuplicateAndDisabledProfiles(t *testing.T) {
	profile := Profile{
		ID:             "codex-default",
		DisplayName:    "Codex",
		ProtocolFamily: "codex",
		CommandName:    "codex",
		Enabled:        false,
	}
	if _, err := NewRegistry([]Profile{profile, profile}); err == nil {
		t.Fatal("expected duplicate profile error")
	}
	registry, err := NewRegistry([]Profile{profile})
	if err != nil {
		t.Fatalf("create registry: %v", err)
	}
	if _, err := registry.Resolve(profile.ID); err == nil || !strings.Contains(err.Error(), "disabled") {
		t.Fatalf("expected disabled profile error, got %v", err)
	}
}

func TestRegistryResolvesCommandFromPath(t *testing.T) {
	executable, err := os.Executable()
	if err != nil {
		t.Fatalf("locate test executable: %v", err)
	}
	t.Setenv("PATH", filepath.Dir(executable))
	registry, err := NewRegistry([]Profile{{
		ID:             "codex-on-path",
		DisplayName:    "Codex PATH",
		ProtocolFamily: "codex",
		CommandName:    filepath.Base(executable),
		Enabled:        true,
	}})
	if err != nil {
		t.Fatalf("create registry: %v", err)
	}
	resolved, err := registry.Resolve("codex-on-path")
	if err != nil {
		t.Fatalf("resolve command: %v", err)
	}
	if !strings.EqualFold(resolved.Executable, executable) {
		t.Fatalf("resolved %q, want %q", resolved.Executable, executable)
	}
}

func TestResolvedProfileCannotMutateRegistry(t *testing.T) {
	executable, err := os.Executable()
	if err != nil {
		t.Fatalf("locate test executable: %v", err)
	}
	registry, err := NewRegistry([]Profile{{
		ID:             "immutable",
		DisplayName:    "不可变配置",
		ProtocolFamily: "claude",
		CommandName:    "claude",
		PathOverride:   executable,
		FixedArgs:      []string{"--original"},
		Enabled:        true,
	}})
	if err != nil {
		t.Fatalf("create registry: %v", err)
	}
	resolved, err := registry.Resolve("immutable")
	if err != nil {
		t.Fatalf("resolve profile: %v", err)
	}
	resolved.Profile.FixedArgs[0] = "--mutated"

	resolvedAgain, err := registry.Resolve("immutable")
	if err != nil {
		t.Fatalf("resolve profile again: %v", err)
	}
	if resolvedAgain.Profile.FixedArgs[0] != "--original" {
		t.Fatalf("registry profile was mutated: %+v", resolvedAgain.Profile)
	}
}

func newFakeHost(t *testing.T, provider, behavior string) *Host {
	t.Helper()
	executable, err := os.Executable()
	if err != nil {
		t.Fatalf("locate test executable: %v", err)
	}
	host, err := New(provider, executable, nil)
	if err != nil {
		t.Fatalf("create fake host: %v", err)
	}
	setBackendEnvironment(t, host, behavior)
	return host
}

// setBackendEnvironment is intentionally implemented through construction data:
// tests replace the process environment before execution because MultiCA copies it
// when spawning the configured executable.
func setBackendEnvironment(t *testing.T, _ *Host, behavior string) {
	t.Helper()
	t.Setenv("COLLIE_FAKE_AGENT", behavior)
}

func containsContent(events []Event, content string) bool {
	for _, event := range events {
		if event.Content == content {
			return true
		}
	}
	return false
}

func runFakeClaude() {
	scanner := bufio.NewScanner(os.Stdin)
	if !scanner.Scan() {
		return
	}
	fmt.Println(`{"type":"system","subtype":"init","session_id":"claude-session"}`)
	fmt.Println(`{"type":"assistant","session_id":"claude-session","message":{"role":"assistant","content":[{"type":"text","text":"Claude 正在执行"}]}}`)
	fmt.Println(`{"type":"result","subtype":"success","is_error":false,"session_id":"claude-session","result":"Claude 已完成"}`)
}

func runFakeClaudeArgs() {
	scanner := bufio.NewScanner(os.Stdin)
	if !scanner.Scan() {
		return
	}
	args := strings.Join(os.Args[1:], " ")
	summary := "参数缺失"
	if strings.Contains(args, "--fixed-proof") && strings.Contains(args, "--custom-proof") {
		summary = "参数已分层"
	}
	fmt.Println(`{"type":"system","subtype":"init","session_id":"claude-args-session"}`)
	fmt.Printf("{\"type\":\"result\",\"subtype\":\"success\",\"is_error\":false,\"session_id\":\"claude-args-session\",\"result\":%q}\n", summary)
}

func runFakeCodex() {
	scanner := bufio.NewScanner(os.Stdin)
	sessionID := "codex-new-session"
	resumed := false
	for scanner.Scan() {
		var request struct {
			ID     int            `json:"id"`
			Method string         `json:"method"`
			Params map[string]any `json:"params"`
		}
		if json.Unmarshal(scanner.Bytes(), &request) != nil {
			continue
		}
		switch request.Method {
		case "initialize":
			fmt.Printf("{\"jsonrpc\":\"2.0\",\"id\":%d,\"result\":{}}\n", request.ID)
		case "thread/resume":
			if value, ok := request.Params["threadId"].(string); ok {
				sessionID = value
			}
			resumed = true
			fmt.Printf("{\"jsonrpc\":\"2.0\",\"id\":%d,\"result\":{\"thread\":{\"id\":%q}}}\n", request.ID, sessionID)
		case "thread/start":
			fmt.Printf("{\"jsonrpc\":\"2.0\",\"id\":%d,\"result\":{\"thread\":{\"id\":%q}}}\n", request.ID, sessionID)
		case "turn/start":
			fmt.Printf("{\"jsonrpc\":\"2.0\",\"id\":%d,\"result\":{}}\n", request.ID)
			fmt.Printf("{\"jsonrpc\":\"2.0\",\"method\":\"turn/started\",\"params\":{\"threadId\":%q,\"turn\":{\"id\":\"turn-1\"}}}\n", sessionID)
			summary := "Codex 已完成"
			if resumed {
				summary = "Codex 已恢复并完成"
			}
			fmt.Printf("{\"jsonrpc\":\"2.0\",\"method\":\"item/completed\",\"params\":{\"threadId\":%q,\"item\":{\"type\":\"agentMessage\",\"id\":\"message-1\",\"text\":%q}}}\n", sessionID, summary)
			fmt.Printf("{\"jsonrpc\":\"2.0\",\"method\":\"turn/completed\",\"params\":{\"threadId\":%q,\"turn\":{\"id\":\"turn-1\",\"status\":\"completed\"}}}\n", sessionID)
			return
		}
	}
}
