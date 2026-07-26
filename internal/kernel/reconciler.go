package kernel

import (
	"context"
	"errors"
	"fmt"
	"time"
)

// ReconcileDecision is the Kernel-owned consequence of one Runtime condition.
type ReconcileDecision struct {
	RunStatus        string
	TaskStatus       string
	InterventionKind string
}

// ReconcileObservation maps provider-neutral observations to control-plane state.
func ReconcileObservation(observation RunObservation) ReconcileDecision {
	switch observation.Status {
	case "waiting_input":
		return ReconcileDecision{"waiting_input", "needs_attention", "input_required"}
	case "blocked":
		return ReconcileDecision{"blocked", "needs_attention", "run_blocked"}
	case "unknown":
		return ReconcileDecision{"unknown", "needs_attention", "status_unknown"}
	case "stalled":
		return ReconcileDecision{"unknown", "needs_attention", "run_stalled"}
	default:
		return ReconcileDecision{"running", "running", ""}
	}
}

// ReconcileStalledRun never guesses completion from an inactive Runtime.
func ReconcileStalledRun() ReconcileDecision {
	return ReconcileDecision{"unknown", "needs_attention", "run_stalled"}
}

// ReconcileStalledRuns marks silent active Runs unknown at the given cutoff.
func (s *Store) ReconcileStalledRuns(cutoff time.Time) error {
	rows, err := s.db.Query(
		`SELECT id FROM runs
		 WHERE status IN ('submitted', 'running') AND last_activity_at < ?`,
		cutoff.UTC().Format(time.RFC3339Nano),
	)
	if err != nil {
		return fmt.Errorf("find stalled runs: %w", err)
	}
	var runIDs []string
	for rows.Next() {
		var runID string
		if err := rows.Scan(&runID); err != nil {
			rows.Close()
			return fmt.Errorf("scan stalled run: %w", err)
		}
		runIDs = append(runIDs, runID)
	}
	if err := rows.Close(); err != nil {
		return fmt.Errorf("close stalled runs: %w", err)
	}
	for _, runID := range runIDs {
		if err := s.RecordRunObservation(runID, RunObservation{
			Status:          "stalled",
			ProgressSummary: "长时间没有收到执行进展",
			CurrentActivity: "等待用户处理",
		}); err != nil {
			return err
		}
	}
	return nil
}

// RunReconciler periodically detects stalled Runs until Kernel shutdown.
func RunReconciler(
	ctx context.Context,
	store *Store,
	interval time.Duration,
	stallAfter time.Duration,
) error {
	ticker := time.NewTicker(interval)
	defer ticker.Stop()
	for {
		select {
		case <-ctx.Done():
			return nil
		case now := <-ticker.C:
			if store == nil {
				return errors.New("reconciler store is not configured")
			}
			if err := store.ReconcileStalledRuns(now.Add(-stallAfter)); err != nil {
				return err
			}
		}
	}
}
