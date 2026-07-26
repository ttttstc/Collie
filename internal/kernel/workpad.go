package kernel

import (
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"time"
)

// ExecutionWorkpad is the single persistent execution notebook owned by one Task.
type ExecutionWorkpad struct {
	TaskID               string   `json:"task_id"`
	Steps                []string `json:"steps"`
	VerificationProgress []string `json:"verification_progress"`
	Notes                []string `json:"notes"`
	Confusions           []string `json:"confusions"`
	HandoffSummary       string   `json:"handoff_summary"`
	SourceRunID          string   `json:"source_run_id"`
	SourceBindingID      string   `json:"source_binding_id"`
	Revision             int      `json:"revision"`
	UpdatedAt            string   `json:"updated_at"`
}

// ExecutionWorkpadInput contains only execution-owned fields.
type ExecutionWorkpadInput struct {
	Steps                []string `json:"steps"`
	VerificationProgress []string `json:"verification_progress"`
	Notes                []string `json:"notes"`
	Confusions           []string `json:"confusions"`
	HandoffSummary       string   `json:"handoff_summary"`
}

// GetExecutionWorkpad returns the one Workpad attached to a Task.
func (s *Store) GetExecutionWorkpad(taskID string) (ExecutionWorkpad, error) {
	var workpad ExecutionWorkpad
	var stepsJSON, verificationJSON, notesJSON, confusionsJSON string
	err := s.db.QueryRow(
		`SELECT task_id, steps_json, verification_progress_json, notes_json,
		        confusions_json, handoff_summary, source_run_id,
		        source_binding_id, revision, updated_at
		 FROM execution_workpads WHERE task_id = ?`,
		taskID,
	).Scan(
		&workpad.TaskID,
		&stepsJSON,
		&verificationJSON,
		&notesJSON,
		&confusionsJSON,
		&workpad.HandoffSummary,
		&workpad.SourceRunID,
		&workpad.SourceBindingID,
		&workpad.Revision,
		&workpad.UpdatedAt,
	)
	if errors.Is(err, sql.ErrNoRows) {
		return ExecutionWorkpad{}, ErrTaskNotReady
	}
	if err != nil {
		return ExecutionWorkpad{}, fmt.Errorf("get execution workpad: %w", err)
	}
	if err := decodeWorkpadLists(
		&workpad,
		stepsJSON,
		verificationJSON,
		notesJSON,
		confusionsJSON,
	); err != nil {
		return ExecutionWorkpad{}, err
	}
	return workpad, nil
}

func (s *Store) listExecutionWorkpads(
	missionID string,
) ([]ExecutionWorkpad, error) {
	rows, err := s.db.Query(
		`SELECT w.task_id, w.steps_json, w.verification_progress_json,
		        w.notes_json, w.confusions_json, w.handoff_summary,
		        w.source_run_id, w.source_binding_id, w.revision, w.updated_at
		 FROM execution_workpads w
		 JOIN tasks t ON t.id = w.task_id
		 WHERE t.mission_id = ?
		 ORDER BY t.stage_position, t.task_position`,
		missionID,
	)
	if err != nil {
		return nil, fmt.Errorf("list execution workpads: %w", err)
	}
	defer rows.Close()
	workpads := []ExecutionWorkpad{}
	for rows.Next() {
		var workpad ExecutionWorkpad
		var stepsJSON, verificationJSON, notesJSON, confusionsJSON string
		if err := rows.Scan(
			&workpad.TaskID,
			&stepsJSON,
			&verificationJSON,
			&notesJSON,
			&confusionsJSON,
			&workpad.HandoffSummary,
			&workpad.SourceRunID,
			&workpad.SourceBindingID,
			&workpad.Revision,
			&workpad.UpdatedAt,
		); err != nil {
			return nil, fmt.Errorf("scan execution workpad: %w", err)
		}
		if err := decodeWorkpadLists(
			&workpad,
			stepsJSON,
			verificationJSON,
			notesJSON,
			confusionsJSON,
		); err != nil {
			return nil, err
		}
		workpads = append(workpads, workpad)
	}
	return workpads, rows.Err()
}

// UpdateExecutionWorkpad changes execution notes without accepting plan-owned fields.
func (s *Store) UpdateExecutionWorkpad(
	taskID string,
	input ExecutionWorkpad,
) (ExecutionWorkpad, error) {
	return s.updateExecutionWorkpad(taskID, ExecutionWorkpadInput{
		Steps: input.Steps, VerificationProgress: input.VerificationProgress,
		Notes: input.Notes, Confusions: input.Confusions,
		HandoffSummary: input.HandoffSummary,
	})
}

func (s *Store) updateExecutionWorkpad(
	taskID string,
	input ExecutionWorkpadInput,
) (ExecutionWorkpad, error) {
	stepsJSON, err := json.Marshal(nonNilStrings(input.Steps))
	if err != nil {
		return ExecutionWorkpad{}, err
	}
	verificationJSON, err := json.Marshal(nonNilStrings(input.VerificationProgress))
	if err != nil {
		return ExecutionWorkpad{}, err
	}
	notesJSON, err := json.Marshal(nonNilStrings(input.Notes))
	if err != nil {
		return ExecutionWorkpad{}, err
	}
	confusionsJSON, err := json.Marshal(nonNilStrings(input.Confusions))
	if err != nil {
		return ExecutionWorkpad{}, err
	}
	now := time.Now().UTC().Format(time.RFC3339Nano)
	result, err := s.db.Exec(
		`UPDATE execution_workpads
		 SET steps_json = ?, verification_progress_json = ?, notes_json = ?,
		     confusions_json = ?, handoff_summary = ?, revision = revision + 1,
		     updated_at = ?
		 WHERE task_id = ?`,
		string(stepsJSON),
		string(verificationJSON),
		string(notesJSON),
		string(confusionsJSON),
		input.HandoffSummary,
		now,
		taskID,
	)
	if err != nil {
		return ExecutionWorkpad{}, fmt.Errorf("update execution workpad: %w", err)
	}
	affected, err := result.RowsAffected()
	if err != nil || affected != 1 {
		return ExecutionWorkpad{}, ErrTaskNotReady
	}
	return s.GetExecutionWorkpad(taskID)
}

func decodeWorkpadLists(
	workpad *ExecutionWorkpad,
	stepsJSON string,
	verificationJSON string,
	notesJSON string,
	confusionsJSON string,
) error {
	targets := []struct {
		raw    string
		target *[]string
	}{
		{stepsJSON, &workpad.Steps},
		{verificationJSON, &workpad.VerificationProgress},
		{notesJSON, &workpad.Notes},
		{confusionsJSON, &workpad.Confusions},
	}
	for _, item := range targets {
		if err := json.Unmarshal([]byte(item.raw), item.target); err != nil {
			return fmt.Errorf("decode execution workpad: %w", err)
		}
	}
	return nil
}

func nonNilStrings(items []string) []string {
	if items == nil {
		return []string{}
	}
	return items
}

func appendUnique(items []string, additions ...string) []string {
	seen := make(map[string]bool, len(items)+len(additions))
	result := make([]string, 0, len(items)+len(additions))
	for _, item := range append(append([]string{}, items...), additions...) {
		if item != "" && !seen[item] {
			seen[item] = true
			result = append(result, item)
		}
	}
	return result
}

func mergeExecutionReportIntoWorkpad(
	transaction *sql.Tx,
	run RunRecord,
	report ExecutionReport,
	now string,
) error {
	var stepsJSON, verificationJSON, notesJSON, confusionsJSON string
	var handoff string
	if err := transaction.QueryRow(
		`SELECT steps_json, verification_progress_json, notes_json,
		        confusions_json, handoff_summary
		 FROM execution_workpads WHERE task_id = ?`,
		run.TaskID,
	).Scan(
		&stepsJSON,
		&verificationJSON,
		&notesJSON,
		&confusionsJSON,
		&handoff,
	); err != nil {
		return fmt.Errorf("load report workpad: %w", err)
	}
	workpad := ExecutionWorkpad{}
	if err := decodeWorkpadLists(
		&workpad,
		stepsJSON,
		verificationJSON,
		notesJSON,
		confusionsJSON,
	); err != nil {
		return err
	}
	workpad.Steps = appendUnique(workpad.Steps, report.CompletedWork...)
	for _, verification := range report.VerificationResults {
		workpad.VerificationProgress = appendUnique(
			workpad.VerificationProgress,
			fmt.Sprintf(
				"%s：%s；%s",
				verification.Name,
				verification.Status,
				verification.Details,
			),
		)
	}
	workpad.Notes = appendUnique(workpad.Notes, report.Issues...)
	workpad.Notes = appendUnique(workpad.Notes, report.Deviations...)
	workpad.Confusions = appendUnique(workpad.Confusions, report.UnresolvedQuestions...)
	if report.HandoffSummary != "" {
		handoff = report.HandoffSummary
	}
	stepsJSON, verificationJSON, notesJSON, confusionsJSON, err :=
		encodeWorkpadLists(workpad)
	if err != nil {
		return err
	}
	if _, err := transaction.Exec(
		`UPDATE execution_workpads
		 SET steps_json = ?, verification_progress_json = ?, notes_json = ?,
		     confusions_json = ?, handoff_summary = ?, source_run_id = ?,
		     source_binding_id = ?, revision = revision + 1, updated_at = ?
		 WHERE task_id = ?`,
		stepsJSON,
		verificationJSON,
		notesJSON,
		confusionsJSON,
		handoff,
		run.ID,
		run.BindingID,
		now,
		run.TaskID,
	); err != nil {
		return fmt.Errorf("merge report into workpad: %w", err)
	}
	return nil
}

func encodeWorkpadLists(
	workpad ExecutionWorkpad,
) (steps string, verification string, notes string, confusions string, err error) {
	values := []struct {
		items []string
		out   *string
	}{
		{workpad.Steps, &steps},
		{workpad.VerificationProgress, &verification},
		{workpad.Notes, &notes},
		{workpad.Confusions, &confusions},
	}
	for _, value := range values {
		encoded, encodeErr := json.Marshal(nonNilStrings(value.items))
		if encodeErr != nil {
			return "", "", "", "", encodeErr
		}
		*value.out = string(encoded)
	}
	return steps, verification, notes, confusions, nil
}
