package kernel

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"time"

	"github.com/ttttstc/Collie/internal/runtime/localcli"
)

// LocalCLITaskExecutor runs published Tasks through Claude or Codex Runtime Profiles.
type LocalCLITaskExecutor struct {
	store  *Store
	logger *slog.Logger
}

// NewLocalCLITaskExecutor connects Task execution to the reused local CLI Host.
func NewLocalCLITaskExecutor(store *Store, logger *slog.Logger) *LocalCLITaskExecutor {
	return &LocalCLITaskExecutor{store: store, logger: logger}
}

// Execute implements the provider-neutral TaskExecutor contract.
func (executor *LocalCLITaskExecutor) Execute(
	ctx context.Context,
	request TaskExecutionRequest,
	observe func(RunObservation),
) (TaskExecutionResult, error) {
	if executor == nil || executor.store == nil {
		return TaskExecutionResult{}, errors.New("local CLI task executor is not configured")
	}
	profile, err := executor.store.RuntimeProfile(request.RuntimeID)
	if err != nil {
		return TaskExecutionResult{}, err
	}
	registry, err := localcli.NewRegistry([]localcli.Profile{{
		ID:             profile.ID,
		DisplayName:    profile.DisplayName,
		ProtocolFamily: profile.ProtocolFamily,
		CommandName:    profile.CommandName,
		PathOverride:   profile.PathOverride,
		FixedArgs:      profile.FixedArgs,
		Enabled:        profile.Enabled,
	}})
	if err != nil {
		return TaskExecutionResult{}, fmt.Errorf("configure task runtime: %w", err)
	}
	host, err := registry.Open(profile.ID, executor.logger)
	if err != nil {
		return TaskExecutionResult{}, fmt.Errorf("open task runtime: %w", err)
	}
	report, err := host.Execute(ctx, localcli.Request{
		Prompt:          request.Prompt,
		Workspace:       request.Workspace,
		Model:           request.Model,
		ThinkingLevel:   request.ThinkingLevel,
		ResumeSessionID: request.ResumeSessionID,
		Timeout:         2 * time.Hour,
	}, func(event localcli.Event) {
		if observe == nil {
			return
		}
		activity := event.Tool
		if activity == "" {
			activity = event.Status
		}
		observe(RunObservation{
			Status:          normalizeCLIObservationStatus(event.Status),
			ProgressSummary: event.Content,
			CurrentActivity: activity,
			SessionID:       event.SessionID,
		})
	})
	if err != nil {
		return TaskExecutionResult{}, fmt.Errorf("execute local CLI task: %w", err)
	}
	return TaskExecutionResult{
		Status:    report.Status,
		SessionID: report.SessionID,
		RawReport: report.Summary,
		Error:     report.Error,
	}, nil
}

func normalizeCLIObservationStatus(status string) string {
	switch status {
	case "waiting_input", "input_required", "waiting":
		return "waiting_input"
	case "blocked":
		return "blocked"
	case "unknown", "disconnected", "offline":
		return "unknown"
	default:
		return "running"
	}
}
