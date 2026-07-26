package kernel

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"os"
	"path/filepath"
	"time"

	"github.com/ttttstc/Collie/internal/runtime/localcli"
)

// LocalCLIAdvisor executes the suggestion-only Advisor role through one Runtime Profile.
type LocalCLIAdvisor struct {
	store         *Store
	workspaceRoot string
	logger        *slog.Logger
}

// NewLocalCLIAdvisor connects Advisor requests to the selectively reused CLI runtime.
func NewLocalCLIAdvisor(
	store *Store,
	workspaceRoot string,
	logger *slog.Logger,
) *LocalCLIAdvisor {
	return &LocalCLIAdvisor{
		store:         store,
		workspaceRoot: workspaceRoot,
		logger:        logger,
	}
}

// Generate runs the configured Claude or Codex CLI and returns its raw JSON proposal.
func (advisor *LocalCLIAdvisor) Generate(
	ctx context.Context,
	request AdvisorRequest,
) (string, error) {
	if advisor == nil || advisor.store == nil {
		return "", errors.New("local CLI advisor is not configured")
	}
	profile, err := advisor.store.RuntimeProfile(request.RuntimeID)
	if err != nil {
		return "", err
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
		return "", fmt.Errorf("configure advisor runtime: %w", err)
	}
	host, err := registry.Open(profile.ID, advisor.logger)
	if err != nil {
		return "", fmt.Errorf("open advisor runtime: %w", err)
	}
	workspace := filepath.Join(advisor.workspaceRoot, request.Mission.ID, "advisor")
	if err := os.MkdirAll(workspace, 0o755); err != nil {
		return "", fmt.Errorf("create advisor workspace: %w", err)
	}
	report, err := host.Execute(ctx, localcli.Request{
		Prompt:       request.Prompt,
		SystemPrompt: "只生成要求的结构化建议，最终响应必须是一个 JSON 对象。",
		Workspace:    workspace,
		Timeout:      15 * time.Minute,
	}, nil)
	if err != nil {
		return "", fmt.Errorf("execute advisor runtime: %w", err)
	}
	if report.Status != "completed" || report.Summary == "" {
		return "", fmt.Errorf(
			"advisor runtime ended with status %q: %s",
			report.Status,
			report.Error,
		)
	}
	return report.Summary, nil
}
