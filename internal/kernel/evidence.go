package kernel

import (
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"time"
)

type EvidenceReference struct {
	ID                 string          `json:"id"`
	MissionID          string          `json:"mission_id"`
	TaskID             string          `json:"task_id"`
	RunID              string          `json:"run_id"`
	RequirementID      string          `json:"requirement_id"`
	SourceType         string          `json:"source_type"`
	ExternalURI        string          `json:"external_uri"`
	ExternalRef        string          `json:"external_ref"`
	Summary            string          `json:"summary"`
	ValidationStatus   string          `json:"validation_status"`
	ReassessmentStatus string          `json:"reassessment_status"`
	Snapshot           json.RawMessage `json:"snapshot"`
	CollectedAt        string          `json:"collected_at"`
}

type EvidenceInput struct {
	MissionID        string          `json:"mission_id"`
	TaskID           string          `json:"task_id"`
	RunID            string          `json:"run_id"`
	RequirementID    string          `json:"requirement_id"`
	SourceType       string          `json:"source_type"`
	ExternalURI      string          `json:"external_uri"`
	ExternalRef      string          `json:"external_ref"`
	Summary          string          `json:"summary"`
	ValidationStatus string          `json:"validation_status"`
	Snapshot         json.RawMessage `json:"snapshot"`
}

type RequirementAcceptance struct {
	Requirement        CompletionRequirement `json:"requirement"`
	VerificationMethod string                `json:"verification_method"`
	RequiredEvidence   string                `json:"required_evidence"`
	Evidence           []EvidenceReference   `json:"evidence"`
	Satisfied          bool                  `json:"satisfied"`
	Gap                string                `json:"gap"`
}

type MilestoneGateRecord struct {
	ID           string `json:"id"`
	MissionID    string `json:"mission_id"`
	PlanID       string `json:"plan_id"`
	PlanVersion  int    `json:"plan_version"`
	Title        string `json:"title"`
	AfterStageID string `json:"after_stage_id"`
	Approver     string `json:"approver"`
	Final        bool   `json:"final"`
	Status       string `json:"status"`
	UpdatedAt    string `json:"updated_at"`
}

type GateDecision struct {
	ID        string `json:"id"`
	GateID    string `json:"gate_id"`
	Decision  string `json:"decision"`
	Note      string `json:"note"`
	Actor     string `json:"actor"`
	Mock      bool   `json:"mock"`
	DecidedAt string `json:"decided_at"`
}

type GateDecisionInput struct {
	Decision string `json:"decision"`
	Note     string `json:"note"`
	Actor    string `json:"actor"`
	Mock     bool   `json:"mock"`
}

type AcceptanceState struct {
	Requirements []RequirementAcceptance `json:"requirements"`
	Gates        []MilestoneGateRecord   `json:"gates"`
	Decisions    []GateDecision          `json:"decisions"`
}

func materializeMilestoneGates(tx *sql.Tx, version PlanVersion) error {
	now := time.Now().UTC().Format(time.RFC3339Nano)
	for _, gate := range version.Proposal.AcceptancePlan.Gates {
		if _, err := tx.Exec(
			`INSERT INTO milestone_gates
			 (id, mission_id, plan_id, plan_version, title, after_stage_id,
			  approver, final, status, created_at, updated_at)
			 VALUES (?, ?, ?, ?, ?, ?, ?, ?, 'pending', ?, ?)`,
			version.ID+"__"+gate.ID, version.MissionID, version.ID, version.Version,
			gate.Title, gate.AfterStageID, gate.Approver, gate.Final, now, now,
		); err != nil {
			return fmt.Errorf("materialize milestone gate: %w", err)
		}
	}
	return nil
}

func (s *Store) AddEvidence(input EvidenceInput) (EvidenceReference, error) {
	if input.MissionID == "" || input.TaskID == "" || input.RequirementID == "" ||
		input.SourceType == "" || input.ExternalURI == "" || input.Summary == "" {
		return EvidenceReference{}, errors.New("evidence identity, source, URI and summary are required")
	}
	switch input.ValidationStatus {
	case "verified", "pending", "failed", "invalid":
	default:
		return EvidenceReference{}, errors.New("unsupported evidence validation status")
	}
	var associationCount int
	if err := s.db.QueryRow(
		`SELECT COUNT(*)
		 FROM tasks t
		 JOIN completion_requirements r ON r.mission_id = t.mission_id
		 WHERE t.id = ? AND r.id = ? AND t.mission_id = ?`,
		input.TaskID, input.RequirementID, input.MissionID,
	).Scan(&associationCount); err != nil {
		return EvidenceReference{}, err
	}
	if associationCount != 1 {
		return EvidenceReference{}, errors.New("evidence task and requirement must belong to the mission")
	}
	id, err := newID("evidence")
	if err != nil {
		return EvidenceReference{}, err
	}
	now := time.Now().UTC().Format(time.RFC3339Nano)
	if len(input.Snapshot) == 0 {
		input.Snapshot = json.RawMessage(`{}`)
	}
	evidence := EvidenceReference{
		ID: id, MissionID: input.MissionID, TaskID: input.TaskID, RunID: input.RunID,
		RequirementID: input.RequirementID, SourceType: input.SourceType,
		ExternalURI: input.ExternalURI, ExternalRef: input.ExternalRef,
		Summary: input.Summary, ValidationStatus: input.ValidationStatus,
		ReassessmentStatus: "valid", Snapshot: input.Snapshot, CollectedAt: now,
	}
	if _, err := s.db.Exec(
		`INSERT INTO evidence_references
		 (id, mission_id, task_id, run_id, requirement_id, source_type,
		  external_uri, external_ref, summary, validation_status,
		  reassessment_status, snapshot_json, collected_at)
		 VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`,
		evidence.ID, evidence.MissionID, evidence.TaskID, evidence.RunID,
		evidence.RequirementID, evidence.SourceType, evidence.ExternalURI,
		evidence.ExternalRef, evidence.Summary, evidence.ValidationStatus,
		evidence.ReassessmentStatus, string(evidence.Snapshot), evidence.CollectedAt,
	); err != nil {
		return EvidenceReference{}, fmt.Errorf("add evidence: %w", err)
	}
	if err := s.RefreshMilestoneGates(input.MissionID); err != nil {
		return EvidenceReference{}, err
	}
	return evidence, nil
}

func (s *Store) GetAcceptanceState(missionID string) (AcceptanceState, error) {
	mission, err := s.GetMissionDraft(missionID)
	if err != nil {
		return AcceptanceState{}, err
	}
	plan, err := s.GetPlanState(missionID)
	if err != nil {
		return AcceptanceState{}, err
	}
	checks := map[string]AcceptanceCheck{}
	if plan.CurrentVersion != nil {
		for _, check := range plan.CurrentVersion.Proposal.AcceptancePlan.Checks {
			checks[check.RequirementID] = check
		}
	}
	allEvidence, err := s.listEvidence(missionID)
	if err != nil {
		return AcceptanceState{}, err
	}
	state := AcceptanceState{Requirements: []RequirementAcceptance{}, Decisions: []GateDecision{}}
	for _, requirement := range mission.CompletionRequirements {
		check := checks[requirement.ID]
		item := RequirementAcceptance{
			Requirement: requirement, VerificationMethod: check.VerificationMethod,
			RequiredEvidence: check.RequiredEvidence, Evidence: []EvidenceReference{},
			Gap: "尚无已验证证据",
		}
		for _, evidence := range allEvidence {
			if evidence.RequirementID == requirement.ID {
				item.Evidence = append(item.Evidence, evidence)
				if evidence.ValidationStatus == "verified" &&
					evidence.ReassessmentStatus == "valid" {
					item.Satisfied = true
					item.Gap = ""
				}
			}
		}
		state.Requirements = append(state.Requirements, item)
	}
	state.Gates, err = s.listGates(missionID)
	if err != nil {
		return AcceptanceState{}, err
	}
	state.Decisions, err = s.listGateDecisions(missionID)
	return state, err
}

func (s *Store) listEvidence(missionID string) ([]EvidenceReference, error) {
	rows, err := s.db.Query(
		`SELECT id, mission_id, task_id, run_id, requirement_id, source_type,
		        external_uri, external_ref, summary, validation_status,
		        reassessment_status, snapshot_json, collected_at
		 FROM evidence_references WHERE mission_id = ? ORDER BY collected_at`, missionID)
	if err != nil {
		return nil, fmt.Errorf("list evidence: %w", err)
	}
	defer rows.Close()
	items := []EvidenceReference{}
	for rows.Next() {
		var item EvidenceReference
		var snapshot string
		if err := rows.Scan(&item.ID, &item.MissionID, &item.TaskID, &item.RunID,
			&item.RequirementID, &item.SourceType, &item.ExternalURI, &item.ExternalRef,
			&item.Summary, &item.ValidationStatus, &item.ReassessmentStatus,
			&snapshot, &item.CollectedAt); err != nil {
			return nil, err
		}
		item.Snapshot = json.RawMessage(snapshot)
		items = append(items, item)
	}
	return items, rows.Err()
}

func (s *Store) listGates(missionID string) ([]MilestoneGateRecord, error) {
	rows, err := s.db.Query(
		`SELECT g.id, g.mission_id, g.plan_id, g.plan_version, g.title,
		        g.after_stage_id, g.approver, g.final, g.status, g.updated_at
		 FROM milestone_gates g
		 JOIN plan_versions p ON p.id = g.plan_id
		 WHERE g.mission_id = ? AND p.status = 'published'
		 ORDER BY g.final, g.created_at`, missionID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	items := []MilestoneGateRecord{}
	for rows.Next() {
		var item MilestoneGateRecord
		if err := rows.Scan(&item.ID, &item.MissionID, &item.PlanID, &item.PlanVersion,
			&item.Title, &item.AfterStageID, &item.Approver, &item.Final,
			&item.Status, &item.UpdatedAt); err != nil {
			return nil, err
		}
		items = append(items, item)
	}
	return items, rows.Err()
}

func (s *Store) listGateDecisions(missionID string) ([]GateDecision, error) {
	rows, err := s.db.Query(
		`SELECT d.id, d.gate_id, d.decision, d.note, d.actor, d.mock, d.decided_at
		 FROM gate_decisions d JOIN milestone_gates g ON g.id = d.gate_id
		 WHERE g.mission_id = ? ORDER BY d.decided_at`, missionID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	items := []GateDecision{}
	for rows.Next() {
		var item GateDecision
		if err := rows.Scan(&item.ID, &item.GateID, &item.Decision, &item.Note,
			&item.Actor, &item.Mock, &item.DecidedAt); err != nil {
			return nil, err
		}
		items = append(items, item)
	}
	return items, rows.Err()
}

func (s *Store) RefreshMilestoneGates(missionID string) error {
	state, err := s.GetAcceptanceState(missionID)
	if err != nil {
		return err
	}
	tasks, err := s.ListTasks(missionID)
	if err != nil {
		return err
	}
	allEvidence, err := s.listEvidence(missionID)
	if err != nil {
		return err
	}
	now := time.Now().UTC().Format(time.RFC3339Nano)
	for _, gate := range state.Gates {
		if gate.Status == "passed" || gate.Status == "rejected" {
			continue
		}
		ready := true
		found := false
		for _, task := range tasks {
			if task.StageID != gate.AfterStageID {
				continue
			}
			found = true
			if task.Status != "verifying" && task.Status != "passed" {
				ready = false
			}
			hasVerifiedEvidence := false
			for _, evidence := range allEvidence {
				if evidence.TaskID == task.ID &&
					evidence.ValidationStatus == "verified" &&
					evidence.ReassessmentStatus == "valid" {
					hasVerifiedEvidence = true
					break
				}
			}
			if !hasVerifiedEvidence {
				ready = false
			}
		}
		if gate.Final {
			for _, requirement := range state.Requirements {
				if !requirement.Satisfied {
					ready = false
				}
			}
		}
		status := "pending"
		if found && ready {
			status = "awaiting_approval"
		}
		if _, err := s.db.Exec(
			`UPDATE milestone_gates SET status = ?, updated_at = ? WHERE id = ?`,
			status, now, gate.ID); err != nil {
			return err
		}
	}
	return nil
}

func (s *Store) DecideGate(gateID string, input GateDecisionInput) (GateDecision, error) {
	if input.Actor == "" {
		return GateDecision{}, errors.New("gate decision actor is required")
	}
	switch input.Decision {
	case "approved", "rejected":
	case "conditional":
		if input.Note == "" {
			return GateDecision{}, errors.New("conditional approval requires a note")
		}
	default:
		return GateDecision{}, errors.New("unsupported gate decision")
	}
	var gate MilestoneGateRecord
	err := s.db.QueryRow(
		`SELECT id, mission_id, plan_id, plan_version, title, after_stage_id,
		        approver, final, status, updated_at
		 FROM milestone_gates WHERE id = ?`, gateID,
	).Scan(&gate.ID, &gate.MissionID, &gate.PlanID, &gate.PlanVersion, &gate.Title,
		&gate.AfterStageID, &gate.Approver, &gate.Final, &gate.Status, &gate.UpdatedAt)
	if err != nil {
		return GateDecision{}, err
	}
	if input.Mock {
		var demoCount int
		if err := s.db.QueryRow(
			`SELECT COUNT(*) FROM demo_bootstraps WHERE mission_id = ?`,
			gate.MissionID,
		).Scan(&demoCount); err != nil {
			return GateDecision{}, err
		}
		if demoCount != 1 {
			return GateDecision{}, errors.New(
				"mock approval is only available for an explicit demo mission",
			)
		}
	}
	if gate.Status != "awaiting_approval" {
		return GateDecision{}, errors.New("gate is not awaiting approval")
	}
	if gate.Final && input.Decision != "rejected" {
		state, err := s.GetAcceptanceState(gate.MissionID)
		if err != nil {
			return GateDecision{}, err
		}
		for _, requirement := range state.Requirements {
			if !requirement.Satisfied {
				return GateDecision{}, errors.New("final gate has evidence gaps")
			}
		}
	}
	id, err := newID("decision")
	if err != nil {
		return GateDecision{}, err
	}
	now := time.Now().UTC().Format(time.RFC3339Nano)
	decision := GateDecision{ID: id, GateID: gateID, Decision: input.Decision,
		Note: input.Note, Actor: input.Actor, Mock: input.Mock, DecidedAt: now}
	tx, err := s.db.Begin()
	if err != nil {
		return GateDecision{}, err
	}
	defer tx.Rollback()
	if _, err := tx.Exec(
		`INSERT INTO gate_decisions (id, gate_id, decision, note, actor, mock, decided_at)
		 VALUES (?, ?, ?, ?, ?, ?, ?)`,
		id, gateID, input.Decision, input.Note, input.Actor, input.Mock, now); err != nil {
		return GateDecision{}, err
	}
	gateStatus, taskStatus := "passed", "passed"
	if input.Decision == "rejected" {
		gateStatus, taskStatus = "rejected", "needs_attention"
	}
	if _, err := tx.Exec(`UPDATE milestone_gates SET status = ?, updated_at = ? WHERE id = ?`,
		gateStatus, now, gateID); err != nil {
		return GateDecision{}, err
	}
	if _, err := tx.Exec(
		`UPDATE tasks SET status = ? WHERE mission_id = ? AND stage_id = ? AND status = 'verifying'`,
		taskStatus, gate.MissionID, gate.AfterStageID); err != nil {
		return GateDecision{}, err
	}
	if err := appendMissionEvent(tx, gate.MissionID, "gate."+input.Decision,
		gate.Title+"："+input.Actor, now); err != nil {
		return GateDecision{}, err
	}
	if err := tx.Commit(); err != nil {
		return GateDecision{}, err
	}
	if gateStatus == "passed" {
		if err := s.unlockSatisfiedDependencies(gate.MissionID); err != nil {
			return GateDecision{}, err
		}
		if _, err := s.RefreshMissionCompletion(gate.MissionID); err != nil {
			return GateDecision{}, err
		}
	}
	return decision, nil
}

func (s *Store) unlockSatisfiedDependencies(missionID string) error {
	tasks, err := s.ListTasks(missionID)
	if err != nil {
		return err
	}
	statuses := make(map[string]string, len(tasks))
	for _, task := range tasks {
		statuses[task.ID] = task.Status
	}
	for _, task := range tasks {
		if task.Status != "waiting_dependency" {
			continue
		}
		ready := true
		for _, dependency := range task.DependsOn {
			if statuses[dependency] != "passed" {
				ready = false
				break
			}
		}
		if ready {
			if _, err := s.db.Exec(`UPDATE tasks SET status = 'ready' WHERE id = ?`, task.ID); err != nil {
				return err
			}
		}
	}
	return nil
}
