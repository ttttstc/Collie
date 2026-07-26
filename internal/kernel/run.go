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

// ExecutionState is the desktop projection for Tasks and Runs.
type ExecutionState struct {
	Tasks []TaskRecord `json:"tasks"`
	Runs  []RunRecord  `json:"runs"`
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
		`SELECT id, mission_id, plan_id, plan_version, stage_id, title, objective,
		        role, depends_on_json, status, revision
		 FROM tasks WHERE id = ?`,
		id,
	).Scan(
		&task.ID,
		&task.MissionID,
		&task.PlanID,
		&task.PlanVersion,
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
	result, err := transaction.Exec(
		`UPDATE tasks SET status = 'running' WHERE id = ? AND status = 'ready'`,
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
		 (id, task_id, executor_type, runtime_id, workspace, created_at)
		 VALUES (?, ?, 'local_cli', ?, ?, ?)`,
		bindingID,
		task.ID,
		runtimeID,
		workspace,
		now,
	); err != nil {
		return RunRecord{}, fmt.Errorf("create execution binding: %w", err)
	}
	if _, err := transaction.Exec(
		`INSERT INTO runs
		 (id, mission_id, task_id, binding_id, attempt, status, progress_summary,
		  current_activity, last_activity_at, session_id, report_json, error,
		  started_at, finished_at)
		 VALUES (?, ?, ?, ?, 1, 'submitted', ?, '', ?, '', NULL, '', ?, NULL)`,
		run.ID,
		run.MissionID,
		run.TaskID,
		run.BindingID,
		run.ProgressSummary,
		now,
		now,
	); err != nil {
		return RunRecord{}, fmt.Errorf("create run: %w", err)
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

// RecordRunObservation saves the last provider-neutral progress snapshot.
func (s *Store) RecordRunObservation(runID string, observation RunObservation) error {
	now := time.Now().UTC().Format(time.RFC3339Nano)
	_, err := s.db.Exec(
		`UPDATE runs
		 SET status = 'running', progress_summary = ?, current_activity = ?,
		     last_activity_at = ?
		 WHERE id = ? AND status IN ('submitted', 'running')`,
		observation.ProgressSummary,
		observation.CurrentActivity,
		now,
		runID,
	)
	if err != nil {
		return fmt.Errorf("record run observation: %w", err)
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
	taskStatus := "failed"
	runStatus := "failed"
	errorMessage := result.Error
	if executionErr != nil {
		errorMessage = executionErr.Error()
	} else if result.Status == "completed" {
		runStatus = "succeeded"
		parsed, err := ParseExecutionReport(result.RawReport)
		if err == nil {
			encoded, _ := json.Marshal(parsed)
			reportJSON = string(encoded)
			taskStatus = "verifying"
		} else {
			taskStatus = "evidence_insufficient"
			errorMessage = err.Error()
		}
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
		 WHERE id = ? AND status IN ('submitted', 'running')`,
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
	if _, err := transaction.Exec(
		`UPDATE tasks SET status = ? WHERE id = ? AND status = 'running'`,
		taskStatus,
		run.TaskID,
	); err != nil {
		return fmt.Errorf("advance task after run: %w", err)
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
		`SELECT id, mission_id, task_id, binding_id, attempt, status,
		        progress_summary, current_activity, last_activity_at, session_id,
		        report_json, error, started_at, COALESCE(finished_at, '')
		 FROM runs WHERE mission_id = ? ORDER BY started_at, id`,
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
	return ExecutionState{Tasks: tasks, Runs: runs}, nil
}
