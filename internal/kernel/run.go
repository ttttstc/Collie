package kernel

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"time"
)

// ReportArtifact is one output produced by a Run.
type ReportArtifact struct {
	Name string `json:"name"`
	URI  string `json:"uri"`
}

// VerificationResult is one executor-reported check, not yet Collie verification.
type VerificationResult struct {
	Name    string `json:"name"`
	Status  string `json:"status"`
	Details string `json:"details"`
}

// ReportEvidence is one candidate Evidence reference reported by an executor.
type ReportEvidence struct {
	Kind    string `json:"kind"`
	URI     string `json:"uri"`
	Summary string `json:"summary"`
}

// ExecutionReport is the versioned structured handoff produced by a Run.
type ExecutionReport struct {
	SchemaVersion       string               `json:"schema_version"`
	Outcome             string               `json:"outcome"`
	Summary             string               `json:"summary"`
	CompletedWork       []string             `json:"completed_work"`
	RemainingWork       []string             `json:"remaining_work"`
	Artifacts           []ReportArtifact     `json:"artifacts"`
	VerificationResults []VerificationResult `json:"verification_results"`
	Evidence            []ReportEvidence     `json:"evidence"`
	Issues              []string             `json:"issues"`
	Deviations          []string             `json:"deviations"`
	UnresolvedQuestions []string             `json:"unresolved_questions"`
	NextSteps           []string             `json:"next_steps"`
	HandoffSummary      string               `json:"handoff_summary"`
}

// RunObservation is one provider-neutral progress snapshot.
type RunObservation struct {
	Status          string
	ProgressSummary string
	CurrentActivity string
	SessionID       string
	ExternalTaskID  string
	ExternalIssueID string
}

// TaskExecutionRequest is the complete handoff to a direct CLI executor.
type TaskExecutionRequest struct {
	Mission         MissionDraft
	Plan            PlanVersion
	Task            TaskRecord
	RuntimeID       string
	Model           string
	ThinkingLevel   string
	Prompt          string
	Workspace       string
	ResumeSessionID string
}

// TaskExecutionResult is the provider-neutral terminal CLI result.
type TaskExecutionResult struct {
	Status    string
	SessionID string
	RawReport string
	Error     string
}

// TaskExecutor runs one Task and emits normalized observations.
type TaskExecutor interface {
	Execute(context.Context, TaskExecutionRequest, func(RunObservation)) (TaskExecutionResult, error)
}

// TaskExecutorFunc adapts a function to TaskExecutor.
type TaskExecutorFunc func(
	context.Context,
	TaskExecutionRequest,
	func(RunObservation),
) (TaskExecutionResult, error)

// Execute implements TaskExecutor.
func (execute TaskExecutorFunc) Execute(
	ctx context.Context,
	request TaskExecutionRequest,
	observe func(RunObservation),
) (TaskExecutionResult, error) {
	return execute(ctx, request, observe)
}

// RunRecord is Collie's persisted state for one execution attempt.
type RunRecord struct {
	ID              string           `json:"id"`
	MissionID       string           `json:"mission_id"`
	TaskID          string           `json:"task_id"`
	BindingID       string           `json:"binding_id"`
	ExecutorType    string           `json:"executor_type"`
	ExecutorID      string           `json:"executor_id"`
	ExternalTaskID  string           `json:"external_task_id"`
	ExternalIssueID string           `json:"external_issue_id"`
	Attempt         int              `json:"attempt"`
	Status          string           `json:"status"`
	ProgressSummary string           `json:"progress_summary"`
	CurrentActivity string           `json:"current_activity"`
	LastActivityAt  string           `json:"last_activity_at"`
	SessionID       string           `json:"session_id"`
	Report          *ExecutionReport `json:"report"`
	Error           string           `json:"error"`
	StartedAt       string           `json:"started_at"`
	FinishedAt      string           `json:"finished_at,omitempty"`
}

// InterventionRecord is one explicit item requiring user attention.
type InterventionRecord struct {
	ID         string `json:"id"`
	MissionID  string `json:"mission_id"`
	TaskID     string `json:"task_id"`
	RunID      string `json:"run_id"`
	Kind       string `json:"kind"`
	Status     string `json:"status"`
	Detail     string `json:"detail"`
	CreatedAt  string `json:"created_at"`
	ResolvedAt string `json:"resolved_at,omitempty"`
}

// RecoveryRunContext contains inherited executor state for a new Run attempt.
type RecoveryRunContext struct {
	ExecutorType    string
	ExecutorID      string
	RuntimeID       string
	Workspace       string
	Model           string
	ThinkingLevel   string
	ResumeSessionID string
}

// ExecutionBindingRecord is one immutable Task-to-executor assignment attempt.
type ExecutionBindingRecord struct {
	ID              string `json:"id"`
	MissionID       string `json:"mission_id"`
	TaskID          string `json:"task_id"`
	RunID           string `json:"run_id"`
	Attempt         int    `json:"attempt"`
	ExecutorType    string `json:"executor_type"`
	ExecutorID      string `json:"executor_id"`
	RuntimeID       string `json:"runtime_id"`
	Workspace       string `json:"workspace"`
	Model           string `json:"model"`
	ThinkingLevel   string `json:"thinking_level"`
	ExternalTaskID  string `json:"external_task_id"`
	ExternalIssueID string `json:"external_issue_id"`
	CreatedAt       string `json:"created_at"`
}

// ExecutionState is the desktop projection for Tasks and Runs.
type ExecutionState struct {
	Tasks         []TaskRecord             `json:"tasks"`
	Runs          []RunRecord              `json:"runs"`
	Interventions []InterventionRecord     `json:"interventions"`
	Workpads      []ExecutionWorkpad       `json:"workpads"`
	Bindings      []ExecutionBindingRecord `json:"bindings"`
}

// ErrTaskNotReady prevents duplicate or dependency-violating execution.
var ErrTaskNotReady = errors.New("task is not ready")

// ParseExecutionReport parses the executor's final JSON contract.
func ParseExecutionReport(raw string) (ExecutionReport, error) {
	start := strings.Index(raw, "{")
	end := strings.LastIndex(raw, "}")
	if start < 0 || end < start {
		return ExecutionReport{}, errors.New("execution report contains no JSON object")
	}
	var report ExecutionReport
	decoder := json.NewDecoder(strings.NewReader(raw[start : end+1]))
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(&report); err != nil {
		return ExecutionReport{}, fmt.Errorf("decode execution report: %w", err)
	}
	if report.SchemaVersion != "1.0" ||
		(report.Outcome != "completed" &&
			report.Outcome != "partial" &&
			report.Outcome != "blocked") ||
		strings.TrimSpace(report.Summary) == "" ||
		strings.TrimSpace(report.HandoffSummary) == "" {
		return ExecutionReport{}, errors.New("execution report is incomplete or unsupported")
	}
	return report, nil
}

// GetTask returns one current Task.
func (s *Store) GetTask(id string) (TaskRecord, error) {
	var task TaskRecord
	var dependenciesJSON string
	err := s.db.QueryRow(
		`SELECT id, mission_id, plan_id, plan_version, logical_id, stage_id, title, objective,
		        role, depends_on_json, status, revision
		 FROM tasks WHERE id = ?`,
		id,
	).Scan(
		&task.ID,
		&task.MissionID,
		&task.PlanID,
		&task.PlanVersion,
		&task.LogicalID,
		&task.StageID,
		&task.Title,
		&task.Objective,
		&task.Role,
		&dependenciesJSON,
		&task.Status,
		&task.Revision,
	)
	if errors.Is(err, sql.ErrNoRows) {
		return TaskRecord{}, ErrTaskNotReady
	}
	if err != nil {
		return TaskRecord{}, fmt.Errorf("get task: %w", err)
	}
	if err := json.Unmarshal([]byte(dependenciesJSON), &task.DependsOn); err != nil {
		return TaskRecord{}, fmt.Errorf("decode task dependencies: %w", err)
	}
	return task, nil
}

// StartRun atomically binds and starts one ready Task.
func (s *Store) StartRun(
	task TaskRecord,
	runtimeID string,
	workspace string,
) (RunRecord, error) {
	return s.StartRunWithOptions(task, runtimeID, workspace, "", "")
}

// StartRunWithOptions persists Task-level executor settings with its binding.
func (s *Store) StartRunWithOptions(
	task TaskRecord,
	runtimeID string,
	workspace string,
	model string,
	thinkingLevel string,
) (RunRecord, error) {
	runID, err := newID("run")
	if err != nil {
		return RunRecord{}, err
	}
	bindingID, err := newID("binding")
	if err != nil {
		return RunRecord{}, err
	}
	now := time.Now().UTC().Format(time.RFC3339Nano)
	run := RunRecord{
		ID:              runID,
		MissionID:       task.MissionID,
		TaskID:          task.ID,
		BindingID:       bindingID,
		ExecutorType:    "local_cli",
		ExecutorID:      runtimeID,
		Attempt:         1,
		Status:          "submitted",
		ProgressSummary: "已提交到执行器",
		LastActivityAt:  now,
		StartedAt:       now,
	}
	transaction, err := s.db.Begin()
	if err != nil {
		return RunRecord{}, fmt.Errorf("begin run: %w", err)
	}
	defer transaction.Rollback()
	if err := transaction.QueryRow(
		`SELECT COALESCE(MAX(attempt), 0) + 1 FROM runs WHERE task_id = ?`,
		task.ID,
	).Scan(&run.Attempt); err != nil {
		return RunRecord{}, fmt.Errorf("next run attempt: %w", err)
	}
	result, err := transaction.Exec(
		`UPDATE tasks SET status = 'running'
		 WHERE id = ? AND status IN
		 ('ready', 'needs_attention', 'evidence_insufficient', 'failed', 'cancelled')`,
		task.ID,
	)
	if err != nil {
		return RunRecord{}, fmt.Errorf("start task: %w", err)
	}
	affected, err := result.RowsAffected()
	if err != nil || affected != 1 {
		return RunRecord{}, ErrTaskNotReady
	}
	if _, err := transaction.Exec(
		`INSERT INTO execution_bindings
		 (id, task_id, executor_type, runtime_id, workspace, model,
		  thinking_level, executor_id, created_at)
		 VALUES (?, ?, 'local_cli', ?, ?, ?, ?, ?, ?)`,
		bindingID,
		task.ID,
		runtimeID,
		workspace,
		model,
		thinkingLevel,
		runtimeID,
		now,
	); err != nil {
		return RunRecord{}, fmt.Errorf("create execution binding: %w", err)
	}
	if _, err := transaction.Exec(
		`INSERT INTO runs
		 (id, mission_id, task_id, binding_id, attempt, status, progress_summary,
		  current_activity, last_activity_at, session_id, report_json, error,
		  started_at, finished_at)
		 VALUES (?, ?, ?, ?, ?, 'submitted', ?, '', ?, '', NULL, '', ?, NULL)`,
		run.ID,
		run.MissionID,
		run.TaskID,
		run.BindingID,
		run.Attempt,
		run.ProgressSummary,
		now,
		now,
	); err != nil {
		return RunRecord{}, fmt.Errorf("create run: %w", err)
	}
	if run.Attempt > 1 {
		if _, err := transaction.Exec(
			`UPDATE interventions SET status = 'resolved', resolved_at = ?
			 WHERE task_id = ? AND status = 'open'`,
			now,
			task.ID,
		); err != nil {
			return RunRecord{}, fmt.Errorf("resolve retry interventions: %w", err)
		}
	}
	if err := appendMissionEvent(
		transaction,
		task.MissionID,
		"run.submitted",
		"任务已提交到直接 CLI",
		now,
	); err != nil {
		return RunRecord{}, err
	}
	if err := transaction.Commit(); err != nil {
		return RunRecord{}, fmt.Errorf("commit run start: %w", err)
	}
	return run, nil
}

// StartExternalRun binds a ready Task to one external MultiCA Agent or Squad.
func (s *Store) StartExternalRun(
	task TaskRecord,
	executorType string,
	executorID string,
	language string,
) (RunRecord, error) {
	if (executorType != "multica_agent" && executorType != "multica_squad") ||
		strings.TrimSpace(executorID) == "" {
		return RunRecord{}, errors.New("invalid external executor")
	}
	runID, err := newID("run")
	if err != nil {
		return RunRecord{}, err
	}
	bindingID, err := newID("binding")
	if err != nil {
		return RunRecord{}, err
	}
	now := time.Now().UTC().Format(time.RFC3339Nano)
	progress := localized(language, "已提交到 MultiCA", "Submitted to MultiCA")
	run := RunRecord{
		ID: runID, MissionID: task.MissionID, TaskID: task.ID,
		BindingID: bindingID, ExecutorType: executorType, ExecutorID: executorID,
		Attempt: 1, Status: "submitted", ProgressSummary: progress,
		LastActivityAt: now, StartedAt: now,
	}
	transaction, err := s.db.Begin()
	if err != nil {
		return RunRecord{}, fmt.Errorf("begin external run: %w", err)
	}
	defer transaction.Rollback()
	if err := transaction.QueryRow(
		`SELECT COALESCE(MAX(attempt), 0) + 1 FROM runs WHERE task_id = ?`,
		task.ID,
	).Scan(&run.Attempt); err != nil {
		return RunRecord{}, fmt.Errorf("next external run attempt: %w", err)
	}
	result, err := transaction.Exec(
		`UPDATE tasks SET status = 'running'
		 WHERE id = ? AND status IN
		 ('ready', 'needs_attention', 'evidence_insufficient', 'failed', 'cancelled')`,
		task.ID,
	)
	if err != nil {
		return RunRecord{}, fmt.Errorf("start external task: %w", err)
	}
	affected, err := result.RowsAffected()
	if err != nil || affected != 1 {
		return RunRecord{}, ErrTaskNotReady
	}
	if _, err := transaction.Exec(
		`INSERT INTO execution_bindings
		 (id, task_id, executor_type, runtime_id, workspace, model,
		  thinking_level, executor_id, created_at)
		 VALUES (?, ?, ?, 'multica-external', '', '', '', ?, ?)`,
		bindingID,
		task.ID,
		executorType,
		executorID,
		now,
	); err != nil {
		return RunRecord{}, fmt.Errorf("create external binding: %w", err)
	}
	if _, err := transaction.Exec(
		`INSERT INTO runs
		 (id, mission_id, task_id, binding_id, attempt, status, progress_summary,
		  current_activity, last_activity_at, session_id, report_json, error,
		  started_at, finished_at, external_task_id, external_issue_id)
		 VALUES (?, ?, ?, ?, ?, 'submitted', ?, '', ?, '', NULL, '', ?, NULL, '', '')`,
		run.ID,
		run.MissionID,
		run.TaskID,
		run.BindingID,
		run.Attempt,
		run.ProgressSummary,
		now,
		now,
	); err != nil {
		return RunRecord{}, fmt.Errorf("create external run: %w", err)
	}
	if run.Attempt > 1 {
		if _, err := transaction.Exec(
			`UPDATE interventions SET status = 'resolved', resolved_at = ?
			 WHERE task_id = ? AND status = 'open'`,
			now,
			task.ID,
		); err != nil {
			return RunRecord{}, fmt.Errorf("resolve external retry interventions: %w", err)
		}
	}
	if err := appendMissionEvent(
		transaction,
		task.MissionID,
		"run.submitted",
		localized(language, "任务已提交到 MultiCA", "Task submitted to MultiCA"),
		now,
	); err != nil {
		return RunRecord{}, err
	}
	if err := transaction.Commit(); err != nil {
		return RunRecord{}, fmt.Errorf("commit external run: %w", err)
	}
	return run, nil
}

// StartRecoveryRun creates a new attempt without rewriting prior Run history.
func (s *Store) StartRecoveryRun(
	priorRunID string,
	resumeSession bool,
) (RunRecord, RecoveryRunContext, error) {
	var prior RunRecord
	var executorType, executorID, runtimeID, workspace, model, thinkingLevel string
	err := s.db.QueryRow(
		`SELECT r.id, r.mission_id, r.task_id, r.attempt, r.status, r.session_id,
		        b.executor_type, b.executor_id, b.runtime_id, b.workspace,
		        b.model, b.thinking_level
		 FROM runs r
		 JOIN execution_bindings b ON b.id = r.binding_id
		 WHERE r.id = ?
		   AND r.attempt = (
		     SELECT MAX(latest.attempt) FROM runs latest
		     WHERE latest.task_id = r.task_id
		   )`,
		priorRunID,
	).Scan(
		&prior.ID,
		&prior.MissionID,
		&prior.TaskID,
		&prior.Attempt,
		&prior.Status,
		&prior.SessionID,
		&executorType,
		&executorID,
		&runtimeID,
		&workspace,
		&model,
		&thinkingLevel,
	)
	if errors.Is(err, sql.ErrNoRows) {
		return RunRecord{}, RecoveryRunContext{}, ErrTaskNotReady
	}
	if err != nil {
		return RunRecord{}, RecoveryRunContext{}, fmt.Errorf("get prior run: %w", err)
	}
	switch prior.Status {
	case "failed", "cancelled", "blocked", "waiting_input", "unknown", "succeeded":
	default:
		return RunRecord{}, RecoveryRunContext{}, ErrTaskNotReady
	}
	runID, err := newID("run")
	if err != nil {
		return RunRecord{}, RecoveryRunContext{}, err
	}
	bindingID, err := newID("binding")
	if err != nil {
		return RunRecord{}, RecoveryRunContext{}, err
	}
	now := time.Now().UTC().Format(time.RFC3339Nano)
	resumeID := ""
	if resumeSession {
		resumeID = prior.SessionID
	}
	run := RunRecord{
		ID:              runID,
		MissionID:       prior.MissionID,
		TaskID:          prior.TaskID,
		BindingID:       bindingID,
		ExecutorType:    executorType,
		ExecutorID:      executorID,
		Attempt:         prior.Attempt + 1,
		Status:          "submitted",
		ProgressSummary: "已提交恢复执行",
		LastActivityAt:  now,
		SessionID:       resumeID,
		StartedAt:       now,
	}
	transaction, err := s.db.Begin()
	if err != nil {
		return RunRecord{}, RecoveryRunContext{}, fmt.Errorf("begin recovery run: %w", err)
	}
	defer transaction.Rollback()
	update, err := transaction.Exec(
		`UPDATE tasks SET status = 'running'
		 WHERE id = ? AND status IN
		 ('needs_attention', 'failed', 'evidence_insufficient', 'cancelled')`,
		prior.TaskID,
	)
	if err != nil {
		return RunRecord{}, RecoveryRunContext{}, fmt.Errorf("start recovery task: %w", err)
	}
	affected, err := update.RowsAffected()
	if err != nil || affected != 1 {
		return RunRecord{}, RecoveryRunContext{}, ErrTaskNotReady
	}
	if _, err := transaction.Exec(
		`INSERT INTO execution_bindings
		 (id, task_id, executor_type, runtime_id, workspace, model,
		  thinking_level, executor_id, created_at)
		 VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?)`,
		bindingID,
		prior.TaskID,
		executorType,
		runtimeID,
		workspace,
		model,
		thinkingLevel,
		executorID,
		now,
	); err != nil {
		return RunRecord{}, RecoveryRunContext{}, fmt.Errorf("create recovery binding: %w", err)
	}
	if _, err := transaction.Exec(
		`INSERT INTO runs
		 (id, mission_id, task_id, binding_id, attempt, status, progress_summary,
		  current_activity, last_activity_at, session_id, report_json, error,
		  started_at, finished_at)
		 VALUES (?, ?, ?, ?, ?, 'submitted', ?, '', ?, ?, NULL, '', ?, NULL)`,
		run.ID,
		run.MissionID,
		run.TaskID,
		run.BindingID,
		run.Attempt,
		run.ProgressSummary,
		now,
		resumeID,
		now,
	); err != nil {
		return RunRecord{}, RecoveryRunContext{}, fmt.Errorf("create recovery run: %w", err)
	}
	if _, err := transaction.Exec(
		`UPDATE interventions SET status = 'resolved', resolved_at = ?
		 WHERE task_id = ? AND status = 'open'`,
		now,
		prior.TaskID,
	); err != nil {
		return RunRecord{}, RecoveryRunContext{}, fmt.Errorf("resolve interventions: %w", err)
	}
	if err := appendMissionEvent(
		transaction,
		prior.MissionID,
		"run.recovered",
		"用户已启动新的恢复 Run",
		now,
	); err != nil {
		return RunRecord{}, RecoveryRunContext{}, err
	}
	if err := transaction.Commit(); err != nil {
		return RunRecord{}, RecoveryRunContext{}, fmt.Errorf("commit recovery run: %w", err)
	}
	return run, RecoveryRunContext{
		ExecutorType:    executorType,
		ExecutorID:      executorID,
		RuntimeID:       runtimeID,
		Workspace:       workspace,
		Model:           model,
		ThinkingLevel:   thinkingLevel,
		ResumeSessionID: resumeID,
	}, nil
}

// CancelRun records user cancellation before stopping the external executor.
func (s *Store) CancelRun(runID string) error {
	now := time.Now().UTC().Format(time.RFC3339Nano)
	transaction, err := s.db.Begin()
	if err != nil {
		return fmt.Errorf("begin run cancellation: %w", err)
	}
	defer transaction.Rollback()
	var missionID, taskID string
	var attempt int
	if err := transaction.QueryRow(
		`SELECT mission_id, task_id, attempt FROM runs WHERE id = ?`,
		runID,
	).Scan(&missionID, &taskID, &attempt); err != nil {
		return fmt.Errorf("get cancelled run: %w", err)
	}
	update, err := transaction.Exec(
		`UPDATE runs
		 SET status = 'cancelled', progress_summary = '用户已取消执行',
		     current_activity = '', last_activity_at = ?, finished_at = ?
		 WHERE id = ? AND status IN
		 ('submitted', 'running', 'waiting_input', 'blocked', 'unknown')`,
		now,
		now,
		runID,
	)
	if err != nil {
		return fmt.Errorf("cancel run: %w", err)
	}
	affected, err := update.RowsAffected()
	if err != nil {
		return fmt.Errorf("inspect cancelled run: %w", err)
	}
	if affected == 0 {
		return transaction.Commit()
	}
	if _, err := transaction.Exec(
		`UPDATE tasks SET status = 'cancelled'
		 WHERE id = ? AND NOT EXISTS (
		   SELECT 1 FROM runs WHERE task_id = ? AND attempt > ?
		 )`,
		taskID,
		taskID,
		attempt,
	); err != nil {
		return fmt.Errorf("cancel task: %w", err)
	}
	if _, err := transaction.Exec(
		`UPDATE interventions SET status = 'resolved', resolved_at = ?
		 WHERE run_id = ? AND status = 'open'`,
		now,
		runID,
	); err != nil {
		return fmt.Errorf("resolve cancelled interventions: %w", err)
	}
	if err := appendMissionEvent(
		transaction,
		missionID,
		"run.cancelled",
		"用户已取消 Run",
		now,
	); err != nil {
		return err
	}
	if err := transaction.Commit(); err != nil {
		return fmt.Errorf("commit run cancellation: %w", err)
	}
	return nil
}

// RecordRunObservation saves the last provider-neutral progress snapshot.
func (s *Store) RecordRunObservation(runID string, observation RunObservation) error {
	now := time.Now().UTC().Format(time.RFC3339Nano)
	decision := ReconcileObservation(observation)
	transaction, err := s.db.Begin()
	if err != nil {
		return fmt.Errorf("begin run observation: %w", err)
	}
	defer transaction.Rollback()
	var missionID, taskID string
	if err := transaction.QueryRow(
		`SELECT mission_id, task_id FROM runs WHERE id = ?`,
		runID,
	).Scan(&missionID, &taskID); err != nil {
		return fmt.Errorf("locate observed run: %w", err)
	}
	runUpdate, err := transaction.Exec(
		`UPDATE runs
		 SET status = ?, progress_summary = ?, current_activity = ?,
		     last_activity_at = ?,
		     session_id = CASE WHEN ? <> '' THEN ? ELSE session_id END,
		     external_task_id = CASE WHEN ? <> '' THEN ? ELSE external_task_id END,
		     external_issue_id = CASE WHEN ? <> '' THEN ? ELSE external_issue_id END
		 WHERE id = ? AND status IN ('submitted', 'running', 'waiting_input', 'blocked')
		   AND NOT EXISTS (
		     SELECT 1 FROM runs newer
		     WHERE newer.task_id = runs.task_id AND newer.attempt > runs.attempt
		   )`,
		decision.RunStatus,
		observation.ProgressSummary,
		observation.CurrentActivity,
		now,
		observation.SessionID,
		observation.SessionID,
		observation.ExternalTaskID,
		observation.ExternalTaskID,
		observation.ExternalIssueID,
		observation.ExternalIssueID,
		runID,
	)
	if err != nil {
		return fmt.Errorf("record run observation: %w", err)
	}
	affected, err := runUpdate.RowsAffected()
	if err != nil {
		return fmt.Errorf("inspect run observation: %w", err)
	}
	if affected == 0 {
		return transaction.Commit()
	}
	if decision.InterventionKind != "" {
		if _, err := transaction.Exec(
			`UPDATE tasks SET status = ? WHERE id = ? AND status IN ('running', 'needs_attention')`,
			decision.TaskStatus,
			taskID,
		); err != nil {
			return fmt.Errorf("reconcile observed task: %w", err)
		}
		interventionID, err := newID("intervention")
		if err != nil {
			return err
		}
		if _, err := transaction.Exec(
			`UPDATE interventions SET status = 'resolved', resolved_at = ?
			 WHERE run_id = ? AND status = 'open' AND kind <> ?`,
			now,
			runID,
			decision.InterventionKind,
		); err != nil {
			return fmt.Errorf("resolve superseded intervention: %w", err)
		}
		if _, err := transaction.Exec(
			`INSERT INTO interventions
			 (id, mission_id, task_id, run_id, kind, status, detail, created_at)
			 SELECT ?, ?, ?, ?, ?, 'open', ?, ?
			 WHERE NOT EXISTS (
			   SELECT 1 FROM interventions
			   WHERE run_id = ? AND kind = ? AND status = 'open'
			 )`,
			interventionID,
			missionID,
			taskID,
			runID,
			decision.InterventionKind,
			observation.ProgressSummary,
			now,
			runID,
			decision.InterventionKind,
		); err != nil {
			return fmt.Errorf("create intervention: %w", err)
		}
	}
	if err := transaction.Commit(); err != nil {
		return fmt.Errorf("commit run observation: %w", err)
	}
	return nil
}

// FinishRun atomically persists terminal Run and next Task state.
func (s *Store) FinishRun(
	run RunRecord,
	result TaskExecutionResult,
	executionErr error,
) error {
	var reportJSON any
	taskStatus := "needs_attention"
	runStatus := "failed"
	interventionKind := "run_failed"
	errorMessage := result.Error
	var parsedReport *ExecutionReport
	if executionErr != nil {
		errorMessage = executionErr.Error()
	} else if result.Status == "completed" {
		runStatus = "succeeded"
		parsed, err := ParseExecutionReport(result.RawReport)
		if err == nil {
			parsedReport = &parsed
			encoded, _ := json.Marshal(parsed)
			reportJSON = string(encoded)
			switch parsed.Outcome {
			case "completed":
				taskStatus = "verifying"
				interventionKind = ""
			case "blocked":
				runStatus = "blocked"
				taskStatus = "needs_attention"
				interventionKind = "run_blocked"
				errorMessage = parsed.Summary
			case "partial":
				taskStatus = "needs_attention"
				interventionKind = "run_incomplete"
				errorMessage = parsed.Summary
			}
		} else {
			taskStatus = "evidence_insufficient"
			interventionKind = "report_missing"
			errorMessage = err.Error()
		}
	} else if result.Status == "cancelled" || result.Status == "aborted" {
		runStatus = "cancelled"
		taskStatus = "cancelled"
		interventionKind = ""
	} else if result.Status == "blocked" {
		runStatus = "blocked"
		interventionKind = "run_blocked"
	} else if result.Status == "unknown" {
		runStatus = "unknown"
		interventionKind = "status_unknown"
	}
	now := time.Now().UTC().Format(time.RFC3339Nano)
	transaction, err := s.db.Begin()
	if err != nil {
		return fmt.Errorf("begin run finish: %w", err)
	}
	defer transaction.Rollback()
	updateResult, err := transaction.Exec(
		`UPDATE runs
		 SET status = ?, session_id = ?, report_json = ?, error = ?,
		     last_activity_at = ?, finished_at = ?
		 WHERE id = ? AND status IN
		 ('submitted', 'running', 'waiting_input', 'blocked', 'unknown')`,
		runStatus,
		result.SessionID,
		reportJSON,
		errorMessage,
		now,
		now,
		run.ID,
	)
	if err != nil {
		return fmt.Errorf("finish run: %w", err)
	}
	affected, err := updateResult.RowsAffected()
	if err != nil {
		return fmt.Errorf("inspect finished run: %w", err)
	}
	if affected == 0 {
		return nil
	}
	taskUpdate, err := transaction.Exec(
		`UPDATE tasks SET status = ?
		 WHERE id = ? AND status IN ('running', 'needs_attention')
		   AND NOT EXISTS (
		     SELECT 1 FROM runs WHERE task_id = ? AND attempt > ?
		   )`,
		taskStatus,
		run.TaskID,
		run.TaskID,
		run.Attempt,
	)
	if err != nil {
		return fmt.Errorf("advance task after run: %w", err)
	}
	taskAffected, err := taskUpdate.RowsAffected()
	if err != nil {
		return fmt.Errorf("inspect advanced task: %w", err)
	}
	if taskAffected == 1 {
		if _, err := transaction.Exec(
			`UPDATE interventions SET status = 'resolved', resolved_at = ?
			 WHERE task_id = ? AND status = 'open'`,
			now,
			run.TaskID,
		); err != nil {
			return fmt.Errorf("resolve prior interventions: %w", err)
		}
	}
	if taskAffected == 1 && parsedReport != nil {
		if err := mergeExecutionReportIntoWorkpad(
			transaction,
			run,
			*parsedReport,
			now,
		); err != nil {
			return err
		}
	}
	if taskAffected == 1 && interventionKind != "" {
		interventionID, err := newID("intervention")
		if err != nil {
			return err
		}
		if _, err := transaction.Exec(
			`INSERT INTO interventions
			 (id, mission_id, task_id, run_id, kind, status, detail, created_at)
			 VALUES (?, ?, ?, ?, ?, 'open', ?, ?)`,
			interventionID,
			run.MissionID,
			run.TaskID,
			run.ID,
			interventionKind,
			errorMessage,
			now,
		); err != nil {
			return fmt.Errorf("create terminal intervention: %w", err)
		}
	}
	if err := appendMissionEvent(
		transaction,
		run.MissionID,
		"run.finished",
		"直接 CLI 运行结束，等待控制面验证",
		now,
	); err != nil {
		return err
	}
	if err := transaction.Commit(); err != nil {
		return fmt.Errorf("commit run finish: %w", err)
	}
	return nil
}

// GetExecutionState returns current Tasks and all Run attempts for one Mission.
func (s *Store) GetExecutionState(missionID string) (ExecutionState, error) {
	rows, err := s.db.Query(
		`SELECT r.id, r.mission_id, r.task_id, r.binding_id,
		        b.executor_type, b.executor_id,
		        r.external_task_id, r.external_issue_id,
		        r.attempt, r.status, r.progress_summary, r.current_activity,
		        r.last_activity_at, r.session_id, r.report_json, r.error,
		        r.started_at, COALESCE(r.finished_at, '')
		 FROM runs r
		 JOIN execution_bindings b ON b.id = r.binding_id
		 WHERE r.mission_id = ? ORDER BY r.started_at, r.id`,
		missionID,
	)
	if err != nil {
		return ExecutionState{}, fmt.Errorf("list runs: %w", err)
	}
	runs := []RunRecord{}
	for rows.Next() {
		var run RunRecord
		var reportJSON sql.NullString
		if err := rows.Scan(
			&run.ID,
			&run.MissionID,
			&run.TaskID,
			&run.BindingID,
			&run.ExecutorType,
			&run.ExecutorID,
			&run.ExternalTaskID,
			&run.ExternalIssueID,
			&run.Attempt,
			&run.Status,
			&run.ProgressSummary,
			&run.CurrentActivity,
			&run.LastActivityAt,
			&run.SessionID,
			&reportJSON,
			&run.Error,
			&run.StartedAt,
			&run.FinishedAt,
		); err != nil {
			return ExecutionState{}, fmt.Errorf("scan run: %w", err)
		}
		if reportJSON.Valid {
			var report ExecutionReport
			if err := json.Unmarshal([]byte(reportJSON.String), &report); err != nil {
				return ExecutionState{}, fmt.Errorf("decode run report: %w", err)
			}
			run.Report = &report
		}
		runs = append(runs, run)
	}
	if err := rows.Err(); err != nil {
		return ExecutionState{}, fmt.Errorf("iterate runs: %w", err)
	}
	if err := rows.Close(); err != nil {
		return ExecutionState{}, fmt.Errorf("close run rows: %w", err)
	}
	tasks, err := s.ListTasks(missionID)
	if err != nil {
		return ExecutionState{}, err
	}
	interventions, err := s.listInterventions(missionID)
	if err != nil {
		return ExecutionState{}, err
	}
	workpads, err := s.listExecutionWorkpads(missionID)
	if err != nil {
		return ExecutionState{}, err
	}
	bindings, err := s.listExecutionBindings(missionID)
	if err != nil {
		return ExecutionState{}, err
	}
	return ExecutionState{
		Tasks: tasks, Runs: runs, Interventions: interventions,
		Workpads: workpads, Bindings: bindings,
	}, nil
}

func (s *Store) listExecutionBindings(
	missionID string,
) ([]ExecutionBindingRecord, error) {
	rows, err := s.db.Query(
		`SELECT b.id, r.mission_id, b.task_id, r.id, r.attempt,
		        b.executor_type, b.executor_id, b.runtime_id, b.workspace,
		        b.model, b.thinking_level, r.external_task_id,
		        r.external_issue_id, b.created_at
		 FROM execution_bindings b
		 JOIN runs r ON r.binding_id = b.id
		 WHERE r.mission_id = ?
		 ORDER BY r.started_at, r.id`,
		missionID,
	)
	if err != nil {
		return nil, fmt.Errorf("list execution bindings: %w", err)
	}
	defer rows.Close()
	bindings := []ExecutionBindingRecord{}
	for rows.Next() {
		var binding ExecutionBindingRecord
		if err := rows.Scan(
			&binding.ID,
			&binding.MissionID,
			&binding.TaskID,
			&binding.RunID,
			&binding.Attempt,
			&binding.ExecutorType,
			&binding.ExecutorID,
			&binding.RuntimeID,
			&binding.Workspace,
			&binding.Model,
			&binding.ThinkingLevel,
			&binding.ExternalTaskID,
			&binding.ExternalIssueID,
			&binding.CreatedAt,
		); err != nil {
			return nil, fmt.Errorf("scan execution binding: %w", err)
		}
		bindings = append(bindings, binding)
	}
	return bindings, rows.Err()
}

func (s *Store) listInterventions(missionID string) ([]InterventionRecord, error) {
	rows, err := s.db.Query(
		`SELECT id, mission_id, task_id, run_id, kind, status, detail,
		        created_at, COALESCE(resolved_at, '')
		 FROM interventions WHERE mission_id = ? ORDER BY created_at, id`,
		missionID,
	)
	if err != nil {
		return nil, fmt.Errorf("list interventions: %w", err)
	}
	defer rows.Close()
	records := []InterventionRecord{}
	for rows.Next() {
		var record InterventionRecord
		if err := rows.Scan(
			&record.ID, &record.MissionID, &record.TaskID, &record.RunID,
			&record.Kind, &record.Status, &record.Detail, &record.CreatedAt,
			&record.ResolvedAt,
		); err != nil {
			return nil, fmt.Errorf("scan intervention: %w", err)
		}
		records = append(records, record)
	}
	return records, rows.Err()
}

// GetRunExternalReference returns persisted MultiCA identifiers for an active Run.
func (s *Store) GetRunExternalReference(
	runID string,
) (executorType string, externalTaskID string, externalIssueID string, err error) {
	err = s.db.QueryRow(
		`SELECT b.executor_type, r.external_task_id, r.external_issue_id
		 FROM runs r
		 JOIN execution_bindings b ON b.id = r.binding_id
		 WHERE r.id = ?`,
		runID,
	).Scan(&executorType, &externalTaskID, &externalIssueID)
	if err != nil {
		return "", "", "", fmt.Errorf("get external run reference: %w", err)
	}
	return executorType, externalTaskID, externalIssueID, nil
}

func (s *Store) recoverInterruptedRuns() error {
	type interruptedRun struct {
		id        string
		missionID string
		taskID    string
	}
	rows, err := s.db.Query(
		`SELECT id, mission_id, task_id FROM runs
		 WHERE status IN ('submitted', 'running', 'waiting_input', 'blocked')`,
	)
	if err != nil {
		return fmt.Errorf("find interrupted runs: %w", err)
	}
	var interrupted []interruptedRun
	for rows.Next() {
		var run interruptedRun
		if err := rows.Scan(&run.id, &run.missionID, &run.taskID); err != nil {
			rows.Close()
			return fmt.Errorf("scan interrupted run: %w", err)
		}
		interrupted = append(interrupted, run)
	}
	if err := rows.Close(); err != nil {
		return fmt.Errorf("close interrupted runs: %w", err)
	}
	for _, run := range interrupted {
		transaction, err := s.db.Begin()
		if err != nil {
			return fmt.Errorf("begin interrupted run recovery: %w", err)
		}
		now := time.Now().UTC().Format(time.RFC3339Nano)
		if _, err := transaction.Exec(
			`UPDATE runs
			 SET status = 'unknown', progress_summary = 'Kernel 重启后状态待确认',
			     current_activity = '等待用户处理', last_activity_at = ?
			 WHERE id = ? AND status IN ('submitted', 'running', 'waiting_input', 'blocked')`,
			now,
			run.id,
		); err != nil {
			transaction.Rollback()
			return fmt.Errorf("mark interrupted run unknown: %w", err)
		}
		if _, err := transaction.Exec(
			`UPDATE tasks SET status = 'needs_attention'
			 WHERE id = ? AND status IN ('running', 'needs_attention')`,
			run.taskID,
		); err != nil {
			transaction.Rollback()
			return fmt.Errorf("mark interrupted task for attention: %w", err)
		}
		interventionID, err := newID("intervention")
		if err != nil {
			transaction.Rollback()
			return err
		}
		if _, err := transaction.Exec(
			`INSERT INTO interventions
			 (id, mission_id, task_id, run_id, kind, status, detail, created_at)
			 VALUES (?, ?, ?, ?, 'status_unknown', 'open',
			         'Kernel 重启后无法确认外部执行状态', ?)`,
			interventionID,
			run.missionID,
			run.taskID,
			run.id,
			now,
		); err != nil {
			transaction.Rollback()
			return fmt.Errorf("create restart intervention: %w", err)
		}
		if err := transaction.Commit(); err != nil {
			return fmt.Errorf("commit interrupted run recovery: %w", err)
		}
	}
	return nil
}
