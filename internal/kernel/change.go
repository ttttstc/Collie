package kernel

import (
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"reflect"
	"strings"
	"time"
)

type TaskChange struct {
	ExistingTaskID string `json:"existing_task_id"`
	ProposedTaskID string `json:"proposed_task_id"`
	Action         string `json:"action"`
	Reason         string `json:"reason"`
	Rework         string `json:"rework"`
}

type EvidenceChange struct {
	EvidenceID string `json:"evidence_id"`
	Status     string `json:"status"`
	Reason     string `json:"reason"`
}

type ChangeProposalDocument struct {
	Summary           string           `json:"summary"`
	Level             string           `json:"level"`
	ProposedPlan      PlanProposal     `json:"proposed_plan"`
	TaskChanges       []TaskChange     `json:"task_changes"`
	EvidenceChanges   []EvidenceChange `json:"evidence_changes"`
	RequirementImpact string           `json:"requirement_impact"`
	SuggestedAction   string           `json:"suggested_action"`
}

type ChangeProposal struct {
	ID               string                 `json:"id"`
	MissionID        string                 `json:"mission_id"`
	BasePlanID       string                 `json:"base_plan_id"`
	BasePlanVersion  int                    `json:"base_plan_version"`
	AdvisorRuntimeID string                 `json:"advisor_runtime_id"`
	Reason           string                 `json:"reason"`
	Document         ChangeProposalDocument `json:"document"`
	ApprovalStatus   string                 `json:"approval_status"`
	ApprovedBy       string                 `json:"approved_by"`
	CreatedAt        string                 `json:"created_at"`
	DecidedAt        string                 `json:"decided_at"`
}

type TaskChangeRelation struct {
	ID               string `json:"id"`
	ChangeProposalID string `json:"change_proposal_id"`
	OldTaskID        string `json:"old_task_id"`
	NewTaskID        string `json:"new_task_id"`
	RelationType     string `json:"relation_type"`
	Reason           string `json:"reason"`
}

type ChangeState struct {
	Proposals []ChangeProposal     `json:"proposals"`
	Relations []TaskChangeRelation `json:"relations"`
}

var ErrChangeProposalNotFound = errors.New("change proposal not found")

func ParseChangeProposal(
	raw string,
	mission MissionDraft,
	current PlanVersion,
	tasks []TaskRecord,
	evidence []EvidenceReference,
) (ChangeProposalDocument, error) {
	start := strings.Index(raw, "{")
	end := strings.LastIndex(raw, "}")
	if start < 0 || end < start {
		return ChangeProposalDocument{}, errors.New("advisor output contains no JSON object")
	}
	var document ChangeProposalDocument
	decoder := json.NewDecoder(strings.NewReader(raw[start : end+1]))
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(&document); err != nil {
		return ChangeProposalDocument{}, fmt.Errorf("decode change proposal: %w", err)
	}
	if err := validateChangeProposal(document, mission, current, tasks, evidence); err != nil {
		return ChangeProposalDocument{}, err
	}
	return document, nil
}

func (s *Store) SaveChangeProposal(
	missionID string,
	runtimeID string,
	reason string,
	document ChangeProposalDocument,
) (ChangeProposal, error) {
	if strings.TrimSpace(reason) == "" {
		return ChangeProposal{}, errors.New("change reason is required")
	}
	mission, err := s.GetMissionDraft(missionID)
	if err != nil {
		return ChangeProposal{}, err
	}
	planState, err := s.GetPlanState(missionID)
	if err != nil || planState.CurrentVersion == nil {
		return ChangeProposal{}, errors.New("published plan is required")
	}
	tasks, err := s.ListTasks(missionID)
	if err != nil {
		return ChangeProposal{}, err
	}
	evidence, err := s.listEvidence(missionID)
	if err != nil {
		return ChangeProposal{}, err
	}
	if err := validateChangeProposal(
		document, mission, *planState.CurrentVersion, tasks, evidence,
	); err != nil {
		return ChangeProposal{}, err
	}
	id, err := newID("change")
	if err != nil {
		return ChangeProposal{}, err
	}
	now := time.Now().UTC().Format(time.RFC3339Nano)
	raw, err := json.Marshal(document)
	if err != nil {
		return ChangeProposal{}, err
	}
	proposal := ChangeProposal{
		ID: id, MissionID: missionID, BasePlanID: planState.CurrentVersion.ID,
		BasePlanVersion:  planState.CurrentVersion.Version,
		AdvisorRuntimeID: runtimeID, Reason: reason, Document: document,
		ApprovalStatus: "proposed", CreatedAt: now,
	}
	tx, err := s.db.Begin()
	if err != nil {
		return ChangeProposal{}, err
	}
	defer tx.Rollback()
	if _, err := tx.Exec(
		`INSERT INTO change_proposals
		 (id, mission_id, base_plan_id, base_plan_version, advisor_runtime_id,
		  reason, level, proposal_json, approval_status, approved_by, created_at, decided_at)
		 VALUES (?, ?, ?, ?, ?, ?, ?, ?, 'proposed', '', ?, '')`,
		proposal.ID, proposal.MissionID, proposal.BasePlanID, proposal.BasePlanVersion,
		runtimeID, reason, document.Level, string(raw), now,
	); err != nil {
		return ChangeProposal{}, err
	}
	if err := appendMissionEvent(
		tx, missionID, "change.proposed", "参谋提出计划变更："+reason, now,
	); err != nil {
		return ChangeProposal{}, err
	}
	if err := tx.Commit(); err != nil {
		return ChangeProposal{}, err
	}
	return proposal, nil
}

func (s *Store) GetChangeState(missionID string) (ChangeState, error) {
	rows, err := s.db.Query(
		`SELECT id, mission_id, base_plan_id, base_plan_version, advisor_runtime_id,
		        reason, proposal_json, approval_status, approved_by, created_at, decided_at
		 FROM change_proposals WHERE mission_id = ? ORDER BY created_at`, missionID,
	)
	if err != nil {
		return ChangeState{}, err
	}
	defer rows.Close()
	state := ChangeState{Proposals: []ChangeProposal{}, Relations: []TaskChangeRelation{}}
	for rows.Next() {
		var item ChangeProposal
		var raw string
		if err := rows.Scan(
			&item.ID, &item.MissionID, &item.BasePlanID, &item.BasePlanVersion,
			&item.AdvisorRuntimeID, &item.Reason, &raw, &item.ApprovalStatus,
			&item.ApprovedBy, &item.CreatedAt, &item.DecidedAt,
		); err != nil {
			return ChangeState{}, err
		}
		if err := json.Unmarshal([]byte(raw), &item.Document); err != nil {
			return ChangeState{}, err
		}
		state.Proposals = append(state.Proposals, item)
	}
	if err := rows.Err(); err != nil {
		return ChangeState{}, err
	}
	relationRows, err := s.db.Query(
		`SELECT r.id, r.change_proposal_id, r.old_task_id, r.new_task_id,
		        r.relation_type, r.reason
		 FROM task_change_relations r
		 JOIN change_proposals c ON c.id = r.change_proposal_id
		 WHERE c.mission_id = ? ORDER BY c.created_at, r.id`, missionID,
	)
	if err != nil {
		return ChangeState{}, err
	}
	defer relationRows.Close()
	for relationRows.Next() {
		var item TaskChangeRelation
		if err := relationRows.Scan(
			&item.ID, &item.ChangeProposalID, &item.OldTaskID, &item.NewTaskID,
			&item.RelationType, &item.Reason,
		); err != nil {
			return ChangeState{}, err
		}
		state.Relations = append(state.Relations, item)
	}
	return state, relationRows.Err()
}

func (s *Store) DecideChangeProposal(
	proposalID string,
	decision string,
	actor string,
) (PlanVersion, error) {
	if actor == "" {
		return PlanVersion{}, errors.New("change decision actor is required")
	}
	if decision == "rejected" {
		return PlanVersion{}, s.rejectChangeProposal(proposalID, actor)
	}
	if decision != "approved" {
		return PlanVersion{}, errors.New("unsupported change decision")
	}
	proposal, err := s.getChangeProposal(proposalID)
	if err != nil {
		return PlanVersion{}, err
	}
	if proposal.ApprovalStatus != "proposed" {
		return PlanVersion{}, errors.New("change proposal is already decided")
	}
	current, err := s.getCurrentPlanVersion(proposal.MissionID)
	if err != nil {
		return PlanVersion{}, err
	}
	if current.ID != proposal.BasePlanID {
		return PlanVersion{}, errors.New("change proposal is stale")
	}
	mission, err := s.GetMissionDraft(proposal.MissionID)
	if err != nil {
		return PlanVersion{}, err
	}
	tasks, err := s.ListTasks(proposal.MissionID)
	if err != nil {
		return PlanVersion{}, err
	}
	evidence, err := s.listEvidence(proposal.MissionID)
	if err != nil {
		return PlanVersion{}, err
	}
	if err := validateChangeProposal(
		proposal.Document, mission, current, tasks, evidence,
	); err != nil {
		return PlanVersion{}, fmt.Errorf("change proposal is stale: %w", err)
	}
	return s.publishChangeProposal(proposal, current, actor)
}

func (s *Store) getChangeProposal(id string) (ChangeProposal, error) {
	var proposal ChangeProposal
	var raw string
	err := s.db.QueryRow(
		`SELECT id, mission_id, base_plan_id, base_plan_version, advisor_runtime_id,
		        reason, proposal_json, approval_status, approved_by, created_at, decided_at
		 FROM change_proposals WHERE id = ?`, id,
	).Scan(
		&proposal.ID, &proposal.MissionID, &proposal.BasePlanID,
		&proposal.BasePlanVersion, &proposal.AdvisorRuntimeID, &proposal.Reason,
		&raw, &proposal.ApprovalStatus, &proposal.ApprovedBy,
		&proposal.CreatedAt, &proposal.DecidedAt,
	)
	if errors.Is(err, sql.ErrNoRows) {
		return ChangeProposal{}, ErrChangeProposalNotFound
	}
	if err != nil {
		return ChangeProposal{}, err
	}
	if err := json.Unmarshal([]byte(raw), &proposal.Document); err != nil {
		return ChangeProposal{}, err
	}
	return proposal, nil
}

func (s *Store) rejectChangeProposal(id string, actor string) error {
	now := time.Now().UTC().Format(time.RFC3339Nano)
	result, err := s.db.Exec(
		`UPDATE change_proposals
		 SET approval_status = 'rejected', approved_by = ?, decided_at = ?
		 WHERE id = ? AND approval_status = 'proposed'`,
		actor, now, id,
	)
	if err != nil {
		return err
	}
	changed, _ := result.RowsAffected()
	if changed != 1 {
		return errors.New("change proposal is not awaiting decision")
	}
	return nil
}

func (s *Store) publishChangeProposal(
	proposal ChangeProposal,
	current PlanVersion,
	actor string,
) (PlanVersion, error) {
	versionID, err := newID("plan")
	if err != nil {
		return PlanVersion{}, err
	}
	now := time.Now().UTC().Format(time.RFC3339Nano)
	version := PlanVersion{
		ID: versionID, MissionID: proposal.MissionID,
		Version: current.Version + 1, AdvisorRuntimeID: proposal.AdvisorRuntimeID,
		Status: "published", Proposal: proposal.Document.ProposedPlan, PublishedAt: now,
	}
	raw, err := json.Marshal(version.Proposal)
	if err != nil {
		return PlanVersion{}, err
	}
	changeByProposedID := map[string]TaskChange{}
	newIDByProposedID := map[string]string{}
	for _, change := range proposal.Document.TaskChanges {
		if change.ProposedTaskID == "" {
			continue
		}
		changeByProposedID[change.ProposedTaskID] = change
		if change.Action == "unchanged" {
			newIDByProposedID[change.ProposedTaskID] = change.ExistingTaskID
		} else {
			newIDByProposedID[change.ProposedTaskID] =
				materializedTaskID(version.ID, change.ProposedTaskID)
		}
	}
	tx, err := s.db.Begin()
	if err != nil {
		return PlanVersion{}, err
	}
	defer tx.Rollback()
	if _, err := tx.Exec(
		`INSERT INTO plan_versions
		 (id, mission_id, version, advisor_runtime_id, proposal_json, status, published_at)
		 VALUES (?, ?, ?, ?, ?, 'published', ?)`,
		version.ID, version.MissionID, version.Version, version.AdvisorRuntimeID,
		string(raw), now,
	); err != nil {
		return PlanVersion{}, err
	}
	if _, err := tx.Exec(
		`UPDATE plan_versions SET status = 'superseded' WHERE id = ?`, current.ID,
	); err != nil {
		return PlanVersion{}, err
	}
	if _, err := tx.Exec(
		`UPDATE milestone_gates SET status = 'superseded', updated_at = ?
		 WHERE plan_id = ?`, now, current.ID,
	); err != nil {
		return PlanVersion{}, err
	}
	if _, err := tx.Exec(
		`UPDATE tasks SET current = 0 WHERE mission_id = ? AND current = 1`,
		proposal.MissionID,
	); err != nil {
		return PlanVersion{}, err
	}
	for _, change := range proposal.Document.TaskChanges {
		switch change.Action {
		case "cancel":
			if _, err := tx.Exec(
				`UPDATE tasks SET status = 'cancelled' WHERE id = ?`,
				change.ExistingTaskID,
			); err != nil {
				return PlanVersion{}, err
			}
			if err := insertTaskRelation(
				tx, proposal.ID, change, change.ExistingTaskID, "",
			); err != nil {
				return PlanVersion{}, err
			}
		case "replace":
			if _, err := tx.Exec(
				`UPDATE tasks SET status = 'superseded' WHERE id = ?`,
				change.ExistingTaskID,
			); err != nil {
				return PlanVersion{}, err
			}
			if err := insertTaskRelation(
				tx, proposal.ID, change, change.ExistingTaskID,
				newIDByProposedID[change.ProposedTaskID],
			); err != nil {
				return PlanVersion{}, err
			}
		}
	}
	for stagePosition, stage := range version.Proposal.Stages {
		for taskPosition, planned := range stage.Tasks {
			change := changeByProposedID[planned.ID]
			dependencies := make([]string, len(planned.DependsOn))
			for index, dependency := range planned.DependsOn {
				dependencies[index] = newIDByProposedID[dependency]
			}
			dependenciesJSON, _ := json.Marshal(dependencies)
			if change.Action == "unchanged" {
				if _, err := tx.Exec(
					`UPDATE tasks
					 SET plan_id = ?, plan_version = ?, logical_id = ?, stage_id = ?,
					     stage_position = ?, task_position = ?, title = ?,
					     objective = ?, role = ?, depends_on_json = ?,
					     revision = revision + 1, current = 1
					 WHERE id = ?`,
					version.ID, version.Version, planned.ID, stage.ID,
					stagePosition, taskPosition,
					planned.Title, planned.Objective, planned.Role,
					string(dependenciesJSON), change.ExistingTaskID,
				); err != nil {
					return PlanVersion{}, err
				}
				continue
			}
			status := "ready"
			if len(dependencies) > 0 {
				status = "waiting_dependency"
			}
			newTaskID := newIDByProposedID[planned.ID]
			if _, err := tx.Exec(
				`INSERT INTO tasks
				 (id, mission_id, plan_id, plan_version, logical_id, stage_id, stage_position,
				  task_position, title, objective, role, depends_on_json, status,
				  revision, current)
				 VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, 1, 1)`,
				newTaskID, version.MissionID, version.ID, version.Version, planned.ID, stage.ID,
				stagePosition, taskPosition, planned.Title, planned.Objective,
				planned.Role, string(dependenciesJSON), status,
			); err != nil {
				return PlanVersion{}, err
			}
			if _, err := tx.Exec(
				`INSERT INTO execution_workpads
				 (task_id, steps_json, verification_progress_json, notes_json,
				  confusions_json, handoff_summary, source_run_id, source_binding_id,
				  revision, updated_at)
				 VALUES (?, '[]', '[]', '[]', '[]', '', '', '', 1, ?)`,
				newTaskID, now,
			); err != nil {
				return PlanVersion{}, err
			}
		}
	}
	for _, change := range proposal.Document.EvidenceChanges {
		if _, err := tx.Exec(
			`UPDATE evidence_references SET reassessment_status = ? WHERE id = ?`,
			change.Status, change.EvidenceID,
		); err != nil {
			return PlanVersion{}, err
		}
	}
	if err := materializeMilestoneGates(tx, version); err != nil {
		return PlanVersion{}, err
	}
	if _, err := tx.Exec(
		`UPDATE change_proposals
		 SET approval_status = 'approved', approved_by = ?, decided_at = ?
		 WHERE id = ? AND approval_status = 'proposed'`,
		actor, now, proposal.ID,
	); err != nil {
		return PlanVersion{}, err
	}
	if err := appendMissionEvent(
		tx, proposal.MissionID, "change.approved",
		fmt.Sprintf("批准计划变更并发布版本 %d", version.Version), now,
	); err != nil {
		return PlanVersion{}, err
	}
	if err := tx.Commit(); err != nil {
		return PlanVersion{}, err
	}
	if err := s.unlockSatisfiedDependencies(proposal.MissionID); err != nil {
		return PlanVersion{}, err
	}
	if err := s.RefreshMilestoneGates(proposal.MissionID); err != nil {
		return PlanVersion{}, err
	}
	return version, nil
}

func insertTaskRelation(
	tx *sql.Tx,
	proposalID string,
	change TaskChange,
	oldTaskID string,
	newTaskID string,
) error {
	id, err := newID("relation")
	if err != nil {
		return err
	}
	_, err = tx.Exec(
		`INSERT INTO task_change_relations
		 (id, change_proposal_id, old_task_id, new_task_id, relation_type, reason)
		 VALUES (?, ?, ?, ?, ?, ?)`,
		id, proposalID, oldTaskID, newTaskID, change.Action, change.Reason,
	)
	return err
}

func validateChangeProposal(
	document ChangeProposalDocument,
	mission MissionDraft,
	current PlanVersion,
	tasks []TaskRecord,
	evidence []EvidenceReference,
) error {
	if document.Summary == "" || document.RequirementImpact == "" ||
		document.SuggestedAction == "" {
		return errors.New("change summary, requirement impact and suggested action are required")
	}
	switch document.Level {
	case "local", "major", "full":
	default:
		return errors.New("unsupported change level")
	}
	if err := validatePlanProposal(document.ProposedPlan, mission); err != nil {
		return err
	}
	currentTasks := make(map[string]TaskRecord, len(tasks))
	for _, task := range tasks {
		currentTasks[task.ID] = task
	}
	proposedTasks := map[string]PlanTask{}
	for _, stage := range document.ProposedPlan.Stages {
		for _, task := range stage.Tasks {
			proposedTasks[task.ID] = task
		}
	}
	oldLogicalTasks := map[string]PlanTask{}
	for _, stage := range current.Proposal.Stages {
		for _, task := range stage.Tasks {
			oldLogicalTasks[task.ID] = task
		}
	}
	seenCurrent := map[string]bool{}
	seenProposed := map[string]bool{}
	for _, change := range document.TaskChanges {
		if change.Reason == "" {
			return errors.New("each task change requires a reason")
		}
		switch change.Action {
		case "unchanged", "replace":
			if _, ok := currentTasks[change.ExistingTaskID]; !ok ||
				proposedTasks[change.ProposedTaskID].ID == "" {
				return errors.New("task change references an unknown Task")
			}
		case "cancel":
			if _, ok := currentTasks[change.ExistingTaskID]; !ok ||
				change.ProposedTaskID != "" {
				return errors.New("cancelled task change is invalid")
			}
		case "add":
			if change.ExistingTaskID != "" ||
				proposedTasks[change.ProposedTaskID].ID == "" {
				return errors.New("added task change is invalid")
			}
		default:
			return errors.New("unsupported task change action")
		}
		if change.ExistingTaskID != "" {
			if seenCurrent[change.ExistingTaskID] {
				return errors.New("current Task appears in multiple changes")
			}
			seenCurrent[change.ExistingTaskID] = true
		}
		if change.ProposedTaskID != "" {
			if seenProposed[change.ProposedTaskID] {
				return errors.New("proposed Task appears in multiple changes")
			}
			seenProposed[change.ProposedTaskID] = true
		}
		if change.Action == "unchanged" {
			logicalID := currentTasks[change.ExistingTaskID].LogicalID
			if !reflect.DeepEqual(
				oldLogicalTasks[logicalID], proposedTasks[change.ProposedTaskID],
			) {
				return errors.New("unchanged Task content must remain identical")
			}
		}
	}
	if len(seenCurrent) != len(currentTasks) || len(seenProposed) != len(proposedTasks) {
		return errors.New("task changes must cover every current and proposed Task")
	}
	knownEvidence := map[string]bool{}
	for _, item := range evidence {
		knownEvidence[item.ID] = true
	}
	seenEvidence := map[string]bool{}
	for _, change := range document.EvidenceChanges {
		if !knownEvidence[change.EvidenceID] || seenEvidence[change.EvidenceID] ||
			change.Reason == "" {
			return errors.New("evidence change is invalid")
		}
		switch change.Status {
		case "valid", "reverify", "invalid":
		default:
			return errors.New("unsupported evidence reassessment status")
		}
		seenEvidence[change.EvidenceID] = true
	}
	if len(seenEvidence) != len(knownEvidence) {
		return errors.New("evidence changes must reassess every existing Evidence")
	}
	return nil
}

func buildChangeAdvisorPrompt(
	mission MissionDraft,
	current PlanVersion,
	tasks []TaskRecord,
	evidence []EvidenceReference,
	reason string,
) string {
	planJSON, _ := json.Marshal(current.Proposal)
	tasksJSON, _ := json.Marshal(tasks)
	evidenceJSON, _ := json.Marshal(evidence)
	return fmt.Sprintf(`你是 Collie 的参谋 Agent，只能提出结构化计划变更建议，无权批准或发布。

偏差原因：%s
Mission：%s
当前 Plan Version：%d
当前计划：%s
当前 Task：%s
现有 Evidence：%s

只返回 JSON 对象，字段为：
summary、level(local|major|full)、proposed_plan、task_changes、
evidence_changes、requirement_impact、suggested_action。
task_changes 必须逐一覆盖全部当前和提议 Task：
existing_task_id、proposed_task_id、action(unchanged|cancel|replace|add)、
reason、rework。unchanged 必须保持 Task 内容完全不变。
evidence_changes 必须逐一覆盖全部现有 Evidence：
evidence_id、status(valid|reverify|invalid)、reason。
proposed_plan 必须是完整计划，仍逐条覆盖完成要求并且恰好保留一个最终人工 Gate。`,
		reason, mission.Title, current.Version,
		string(planJSON), string(tasksJSON), string(evidenceJSON),
	)
}
