// Package localcli adapts MultiCA's agent backends to Collie's control plane.
package localcli

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"os"
	"path/filepath"
	"time"

	multicaagent "github.com/multica-ai/multica/server/pkg/agent"
)

// Request contains only the execution inputs owned by Collie.
type Request struct {
	Prompt          string
	SystemPrompt    string
	Workspace       string
	Model           string
	ThinkingLevel   string
	CustomArgs      []string
	ResumeSessionID string
	Timeout         time.Duration
}

// Event is the provider-neutral progress observed during a run.
type Event struct {
	Type      string
	Content   string
	Tool      string
	Status    string
	SessionID string
}

// Report is the provider-neutral final report consumed by Collie's control plane.
type Report struct {
	Status         string
	Summary        string
	Error          string
	SessionID      string
	DurationMS     int64
	ProgressEvents int
}

// Host runs one configured local CLI backend.
type Host struct {
	backend   multicaagent.Backend
	fixedArgs []string
}

// New creates a host for a supported MultiCA protocol backend.
func New(provider, executable string, logger *slog.Logger) (*Host, error) {
	if provider != "claude" && provider != "codex" {
		return nil, fmt.Errorf("unsupported local CLI provider %q", provider)
	}
	if logger == nil {
		logger = slog.New(slog.NewTextHandler(os.Stderr, nil))
	}
	backend, err := multicaagent.New(provider, multicaagent.Config{
		ExecutablePath: executable,
		Logger:         logger,
	})
	if err != nil {
		return nil, fmt.Errorf("create %s backend: %w", provider, err)
	}
	return &Host{backend: backend}, nil
}

// Execute runs a prompt in an existing workspace and reports normalized progress.
func (h *Host) Execute(ctx context.Context, request Request, observe func(Event)) (Report, error) {
	if h == nil || h.backend == nil {
		return Report{}, errors.New("local CLI host is not configured")
	}
	if request.Prompt == "" {
		return Report{}, errors.New("prompt is required")
	}
	workspace, err := validateWorkspace(request.Workspace)
	if err != nil {
		return Report{}, err
	}

	session, err := h.backend.Execute(ctx, request.Prompt, multicaagent.ExecOptions{
		Cwd:             workspace,
		Model:           request.Model,
		SystemPrompt:    request.SystemPrompt,
		ResumeSessionID: request.ResumeSessionID,
		ResumeExpected:  request.ResumeSessionID != "",
		Timeout:         request.Timeout,
		ThinkingLevel:   request.ThinkingLevel,
		ExtraArgs:       append([]string(nil), h.fixedArgs...),
		CustomArgs:      append([]string(nil), request.CustomArgs...),
	})
	if err != nil {
		return Report{}, fmt.Errorf("start local CLI: %w", err)
	}

	progressEvents := 0
	for message := range session.Messages {
		progressEvents++
		if observe != nil {
			observe(Event{
				Type:      string(message.Type),
				Content:   message.Content,
				Tool:      message.Tool,
				Status:    message.Status,
				SessionID: message.SessionID,
			})
		}
	}

	result, ok := <-session.Result
	if !ok {
		return Report{}, errors.New("local CLI ended without a result")
	}
	return Report{
		Status:         result.Status,
		Summary:        result.Output,
		Error:          result.Error,
		SessionID:      result.SessionID,
		DurationMS:     result.DurationMs,
		ProgressEvents: progressEvents,
	}, nil
}

func validateWorkspace(path string) (string, error) {
	if path == "" {
		return "", errors.New("workspace is required")
	}
	absolute, err := filepath.Abs(path)
	if err != nil {
		return "", fmt.Errorf("resolve workspace: %w", err)
	}
	info, err := os.Stat(absolute)
	if err != nil {
		return "", fmt.Errorf("inspect workspace: %w", err)
	}
	if !info.IsDir() {
		return "", fmt.Errorf("workspace %q is not a directory", absolute)
	}
	return absolute, nil
}
