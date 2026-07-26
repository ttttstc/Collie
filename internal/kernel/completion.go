package kernel

import (
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"time"
)

type CompletionExecutor struct {
	Type       string `json:"type"`
	ExecutorID string `json:"executor_id"`
	RunID      string `json:"run_id"`
	Outcome    string `json:"outcome"`
}

type CompletionReport struct {
	MissionID       string               `json:"mission_id"`
	ObjectiveResult string               `json:"objective_result"`
	PlanChanges     []string             `json:"plan_changes"`
	Executors       []CompletionExecutor `json:"executors"`
	Evidence        []EvidenceReference  `json:"evidence"`
	RemainingItems  []string             `json:"remaining_items"`
	ApprovalMode    string               `json:"approval_mode"`
	GeneratedAt     string               `json:"generated_at"`
}

func (s *Store) GetCompletionReport(missionID string) (*CompletionReport, error) {
	var raw string
	err := s.db.QueryRow(
		`SELECT report_json FROM completion_reports WHERE mission_id = ?`,
		missionID,
	).Scan(&raw)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("get completion report: %w", err)
	}
	var report CompletionReport
	if err := json.Unmarshal([]byte(raw), &report); err != nil {
		return nil, fmt.Errorf("decode completion report: %w", err)
	}
	return &report, nil
}

func (s *Store) RefreshMissionCompletion(missionID string) (*CompletionReport, error) {
	if existing, err := s.GetCompletionReport(missionID); err != nil || existing != nil {
		return existing, err
	}
	mission, err := s.GetMissionDraft(missionID)
	if err != nil {
		return nil, err
	}
	tasks, err := s.ListTasks(missionID)
	if err != nil {
		return nil, err
	}
	if len(tasks) == 0 {
		return nil, nil
	}
	for _, task := range tasks {
		if task.Status != "passed" {
			return nil, nil
		}
	}
	acceptance, err := s.GetAcceptanceState(missionID)
	if err != nil {
		return nil, err
	}
	for _, requirement := range acceptance.Requirements {
		if !requirement.Satisfied {
			return nil, nil
		}
	}
	finalPassed := false
	approvalMode := "human"
	for _, gate := range acceptance.Gates {
		if gate.Final && gate.Status == "passed" {
			finalPassed = true
			for _, decision := range acceptance.Decisions {
				if decision.GateID == gate.ID && decision.Mock {
					approvalMode = "mock"
				}
			}
		}
	}
	if !finalPassed {
		return nil, nil
	}
	execution, err := s.GetExecutionState(missionID)
	if err != nil {
		return nil, err
	}
	executors := make([]CompletionExecutor, 0, len(execution.Runs))
	for _, run := range execution.Runs {
		executors = append(executors, CompletionExecutor{
			Type: run.ExecutorType, ExecutorID: run.ExecutorID,
			RunID: run.ID, Outcome: run.Status,
		})
	}
	changes, err := s.GetChangeState(missionID)
	if err != nil {
		return nil, err
	}
	planChanges := []string{}
	for _, change := range changes.Proposals {
		if change.ApprovalStatus == "approved" {
			planChanges = append(planChanges, change.Document.Summary)
		}
	}
	evidence, err := s.listEvidence(missionID)
	if err != nil {
		return nil, err
	}
	now := time.Now().UTC().Format(time.RFC3339Nano)
	report := CompletionReport{
		MissionID: missionID,
		ObjectiveResult: "所有完成要求、有效证据与最终验收均已满足：" +
			mission.Objective,
		PlanChanges: planChanges, Executors: executors, Evidence: evidence,
		RemainingItems: []string{}, ApprovalMode: approvalMode, GeneratedAt: now,
	}
	raw, err := json.Marshal(report)
	if err != nil {
		return nil, err
	}
	tx, err := s.db.Begin()
	if err != nil {
		return nil, err
	}
	defer tx.Rollback()
	if _, err := tx.Exec(
		`INSERT INTO completion_reports (mission_id, report_json, generated_at)
		 VALUES (?, ?, ?)`, missionID, string(raw), now,
	); err != nil {
		return nil, err
	}
	if _, err := tx.Exec(
		`UPDATE missions SET status = 'completed', updated_at = ? WHERE id = ?`,
		now, missionID,
	); err != nil {
		return nil, err
	}
	if err := appendMissionEvent(
		tx, missionID, "mission.completed", "完成要求、证据与最终验收均已满足", now,
	); err != nil {
		return nil, err
	}
	if err := tx.Commit(); err != nil {
		return nil, err
	}
	return &report, nil
}
