package kernel

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"regexp"
	"strings"
	"time"
)

// PlanTask is one independently assignable unit proposed by the Advisor Agent.
type PlanTask struct {
	ID        string   `json:"id"`
	Title     string   `json:"title"`
	Objective string   `json:"objective"`
	Role      string   `json:"role"`
	DependsOn []string `json:"depends_on"`
}

// PlanStage organizes Tasks into a delivery phase.
type PlanStage struct {
	ID        string     `json:"id"`
	Title     string     `json:"title"`
	Objective string     `json:"objective"`
	Tasks     []PlanTask `json:"tasks"`
}

// AcceptanceCheck maps one completion requirement to its planned proof.
type AcceptanceCheck struct {
	RequirementID      string `json:"requirement_id"`
	VerificationMethod string `json:"verification_method"`
	RequiredEvidence   string `json:"required_evidence"`
}

// MilestoneGate is one explicit human approval point.
type MilestoneGate struct {
	ID           string `json:"id"`
	Title        string `json:"title"`
	AfterStageID string `json:"after_stage_id"`
	Approver     string `json:"approver"`
	Final        bool   `json:"final"`
}

// AcceptancePlan preserves the verification commitments created during planning.
type AcceptancePlan struct {
	Checks []AcceptanceCheck `json:"checks"`
	Gates  []MilestoneGate   `json:"gates"`
}

// PlanProposal is structured Advisor output that remains non-authoritative until confirmed.
type PlanProposal struct {
	Summary        string         `json:"summary"`
	Stages         []PlanStage    `json:"stages"`
	AcceptancePlan AcceptancePlan `json:"acceptance_plan"`
}

// PlanDraft is an editable, non-authoritative proposal.
type PlanDraft struct {
	ID               string       `json:"id"`
	MissionID        string       `json:"mission_id"`
	AdvisorRuntimeID string       `json:"advisor_runtime_id"`
	Status           string       `json:"status"`
	Proposal         PlanProposal `json:"proposal"`
	CreatedAt        string       `json:"created_at"`
	UpdatedAt        string       `json:"updated_at"`
}

// PlanVersion is an immutable published delivery plan.
type PlanVersion struct {
	ID               string       `json:"id"`
	MissionID        string       `json:"mission_id"`
	Version          int          `json:"version"`
	AdvisorRuntimeID string       `json:"advisor_runtime_id"`
	Status           string       `json:"status"`
	Proposal         PlanProposal `json:"proposal"`
	PublishedAt      string       `json:"published_at"`
}

// PlanState is the authoritative planning snapshot for one Mission.
type PlanState struct {
	Draft          *PlanDraft   `json:"draft"`
	CurrentVersion *PlanVersion `json:"current_version"`
}

// ErrPlanDraftNotFound is returned when no proposal exists for a Mission.
var ErrPlanDraftNotFound = errors.New("plan draft not found")

// ErrPlanAlreadyPublished protects the immutable first Plan Version.
var ErrPlanAlreadyPublished = errors.New("plan already published")

// AdvisorRequest is the narrow context supplied to an Advisor Agent.
type AdvisorRequest struct {
	Mission   MissionDraft
	RuntimeID string
	Prompt    string
}

// AdvisorGenerator runs one configured Advisor Agent and returns its raw proposal.
type AdvisorGenerator interface {
	Generate(context.Context, AdvisorRequest) (string, error)
}

// AdvisorGeneratorFunc adapts a function to AdvisorGenerator.
type AdvisorGeneratorFunc func(context.Context, AdvisorRequest) (string, error)

// Generate implements AdvisorGenerator.
func (generate AdvisorGeneratorFunc) Generate(
	ctx context.Context,
	request AdvisorRequest,
) (string, error) {
	return generate(ctx, request)
}

// ParsePlanProposal parses and validates Advisor output against Mission commitments.
func ParsePlanProposal(raw string, mission MissionDraft) (PlanProposal, error) {
	start := strings.Index(raw, "{")
	end := strings.LastIndex(raw, "}")
	if start < 0 || end < start {
		return PlanProposal{}, errors.New("advisor output contains no JSON object")
	}
	var proposal PlanProposal
	decoder := json.NewDecoder(strings.NewReader(raw[start : end+1]))
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(&proposal); err != nil {
		return PlanProposal{}, fmt.Errorf("decode advisor plan: %w", err)
	}
	if err := validatePlanProposal(proposal, mission); err != nil {
		return PlanProposal{}, err
	}
	return proposal, nil
}

// SavePlanDraft atomically persists one validated proposal and its audit event.
func (s *Store) SavePlanDraft(
	missionID string,
	runtimeID string,
	proposal PlanProposal,
) (PlanDraft, error) {
	state, err := s.GetPlanState(missionID)
	if err != nil {
		return PlanDraft{}, err
	}
	if state.CurrentVersion != nil {
		return PlanDraft{}, ErrPlanAlreadyPublished
	}
	proposalJSON, err := json.Marshal(proposal)
	if err != nil {
		return PlanDraft{}, fmt.Errorf("encode plan proposal: %w", err)
	}
	draftID, err := newID("plan_draft")
	if err != nil {
		return PlanDraft{}, err
	}
	now := time.Now().UTC().Format(time.RFC3339Nano)
	draft := PlanDraft{
		ID:               draftID,
		MissionID:        missionID,
		AdvisorRuntimeID: runtimeID,
		Status:           "proposed",
		Proposal:         proposal,
		CreatedAt:        now,
		UpdatedAt:        now,
	}

	transaction, err := s.db.Begin()
	if err != nil {
		return PlanDraft{}, fmt.Errorf("begin plan draft save: %w", err)
	}
	defer transaction.Rollback()
	if _, err := transaction.Exec(
		`INSERT INTO mission_advisor_preferences (mission_id, runtime_id)
		 VALUES (?, ?)
		 ON CONFLICT(mission_id) DO UPDATE SET runtime_id = excluded.runtime_id`,
		missionID,
		runtimeID,
	); err != nil {
		return PlanDraft{}, fmt.Errorf("save mission advisor runtime: %w", err)
	}
	if _, err := transaction.Exec(
		`INSERT INTO plan_drafts
		 (mission_id, id, advisor_runtime_id, proposal_json, status, created_at, updated_at)
		 VALUES (?, ?, ?, ?, 'proposed', ?, ?)
		 ON CONFLICT(mission_id) DO UPDATE SET
		   id = excluded.id,
		   advisor_runtime_id = excluded.advisor_runtime_id,
		   proposal_json = excluded.proposal_json,
		   status = 'proposed',
		   created_at = excluded.created_at,
		   updated_at = excluded.updated_at`,
		missionID,
		draft.ID,
		runtimeID,
		string(proposalJSON),
		now,
		now,
	); err != nil {
		return PlanDraft{}, fmt.Errorf("save plan draft: %w", err)
	}
	if err := appendMissionEvent(
		transaction,
		missionID,
		"plan.proposed",
		"参谋生成初始计划草案",
		now,
	); err != nil {
		return PlanDraft{}, err
	}
	if err := transaction.Commit(); err != nil {
		return PlanDraft{}, fmt.Errorf("commit plan draft: %w", err)
	}
	return draft, nil
}

// GetPlanState returns the editable proposal and current immutable version.
func (s *Store) GetPlanState(missionID string) (PlanState, error) {
	state := PlanState{}
	draft, err := s.getPlanDraft(missionID)
	if err == nil {
		state.Draft = &draft
	} else if !errors.Is(err, ErrPlanDraftNotFound) {
		return PlanState{}, err
	}
	version, err := s.getCurrentPlanVersion(missionID)
	if err == nil {
		state.CurrentVersion = &version
	} else if !errors.Is(err, ErrPlanDraftNotFound) {
		return PlanState{}, err
	}
	return state, nil
}

// UpdatePlanDraft saves user edits without making them authoritative.
func (s *Store) UpdatePlanDraft(
	missionID string,
	proposal PlanProposal,
) (PlanDraft, error) {
	state, err := s.GetPlanState(missionID)
	if err != nil {
		return PlanDraft{}, err
	}
	if state.CurrentVersion != nil {
		return PlanDraft{}, ErrPlanAlreadyPublished
	}
	if state.Draft == nil {
		return PlanDraft{}, ErrPlanDraftNotFound
	}
	proposalJSON, err := json.Marshal(proposal)
	if err != nil {
		return PlanDraft{}, fmt.Errorf("encode plan proposal: %w", err)
	}
	now := time.Now().UTC().Format(time.RFC3339Nano)
	transaction, err := s.db.Begin()
	if err != nil {
		return PlanDraft{}, fmt.Errorf("begin plan draft update: %w", err)
	}
	defer transaction.Rollback()
	if _, err := transaction.Exec(
		`UPDATE plan_drafts
		 SET proposal_json = ?, updated_at = ?
		 WHERE mission_id = ? AND status = 'proposed'`,
		string(proposalJSON),
		now,
		missionID,
	); err != nil {
		return PlanDraft{}, fmt.Errorf("update plan draft: %w", err)
	}
	if err := appendMissionEvent(
		transaction,
		missionID,
		"plan.draft_updated",
		"用户更新初始计划草案",
		now,
	); err != nil {
		return PlanDraft{}, err
	}
	if err := transaction.Commit(); err != nil {
		return PlanDraft{}, fmt.Errorf("commit plan draft update: %w", err)
	}
	state.Draft.Proposal = proposal
	state.Draft.UpdatedAt = now
	return *state.Draft, nil
}

// PublishFirstPlanVersion freezes the confirmed initial plan as Version 1.
func (s *Store) PublishFirstPlanVersion(missionID string) (PlanVersion, error) {
	state, err := s.GetPlanState(missionID)
	if err != nil {
		return PlanVersion{}, err
	}
	if state.CurrentVersion != nil {
		return PlanVersion{}, ErrPlanAlreadyPublished
	}
	if state.Draft == nil {
		return PlanVersion{}, ErrPlanDraftNotFound
	}
	versionID, err := newID("plan")
	if err != nil {
		return PlanVersion{}, err
	}
	proposalJSON, err := json.Marshal(state.Draft.Proposal)
	if err != nil {
		return PlanVersion{}, fmt.Errorf("encode published plan: %w", err)
	}
	now := time.Now().UTC().Format(time.RFC3339Nano)
	version := PlanVersion{
		ID:               versionID,
		MissionID:        missionID,
		Version:          1,
		AdvisorRuntimeID: state.Draft.AdvisorRuntimeID,
		Status:           "published",
		Proposal:         state.Draft.Proposal,
		PublishedAt:      now,
	}
	transaction, err := s.db.Begin()
	if err != nil {
		return PlanVersion{}, fmt.Errorf("begin plan publication: %w", err)
	}
	defer transaction.Rollback()
	if _, err := transaction.Exec(
		`INSERT INTO plan_versions
		 (id, mission_id, version, advisor_runtime_id, proposal_json, status, published_at)
		 VALUES (?, ?, 1, ?, ?, 'published', ?)`,
		version.ID,
		missionID,
		version.AdvisorRuntimeID,
		string(proposalJSON),
		now,
	); err != nil {
		if strings.Contains(err.Error(), "UNIQUE constraint failed") {
			return PlanVersion{}, ErrPlanAlreadyPublished
		}
		return PlanVersion{}, fmt.Errorf("publish plan version: %w", err)
	}
	if _, err := transaction.Exec(
		`UPDATE plan_drafts SET status = 'confirmed', updated_at = ? WHERE mission_id = ?`,
		now,
		missionID,
	); err != nil {
		return PlanVersion{}, fmt.Errorf("confirm plan draft: %w", err)
	}
	if err := materializeTasks(transaction, version); err != nil {
		return PlanVersion{}, err
	}
	if err := materializeMilestoneGates(transaction, version); err != nil {
		return PlanVersion{}, err
	}
	if _, err := transaction.Exec(
		`UPDATE missions SET status = 'planned', updated_at = ? WHERE id = ?`,
		now,
		missionID,
	); err != nil {
		return PlanVersion{}, fmt.Errorf("mark mission planned: %w", err)
	}
	if err := appendMissionEvent(
		transaction,
		missionID,
		"plan.published",
		"确认并发布计划版本 1",
		now,
	); err != nil {
		return PlanVersion{}, err
	}
	if err := transaction.Commit(); err != nil {
		if strings.Contains(err.Error(), "UNIQUE constraint failed") {
			return PlanVersion{}, ErrPlanAlreadyPublished
		}
		return PlanVersion{}, fmt.Errorf("commit plan publication: %w", err)
	}
	return version, nil
}

func (s *Store) getPlanDraft(missionID string) (PlanDraft, error) {
	var draft PlanDraft
	var proposalJSON string
	err := s.db.QueryRow(
		`SELECT id, mission_id, advisor_runtime_id, status, proposal_json, created_at, updated_at
		 FROM plan_drafts WHERE mission_id = ?`,
		missionID,
	).Scan(
		&draft.ID,
		&draft.MissionID,
		&draft.AdvisorRuntimeID,
		&draft.Status,
		&proposalJSON,
		&draft.CreatedAt,
		&draft.UpdatedAt,
	)
	if errors.Is(err, sql.ErrNoRows) {
		return PlanDraft{}, ErrPlanDraftNotFound
	}
	if err != nil {
		return PlanDraft{}, fmt.Errorf("get plan draft: %w", err)
	}
	if err := json.Unmarshal([]byte(proposalJSON), &draft.Proposal); err != nil {
		return PlanDraft{}, fmt.Errorf("decode plan draft: %w", err)
	}
	return draft, nil
}

func (s *Store) getCurrentPlanVersion(missionID string) (PlanVersion, error) {
	var version PlanVersion
	var proposalJSON string
	err := s.db.QueryRow(
		`SELECT id, mission_id, version, advisor_runtime_id, status, proposal_json, published_at
		 FROM plan_versions WHERE mission_id = ? ORDER BY version DESC LIMIT 1`,
		missionID,
	).Scan(
		&version.ID,
		&version.MissionID,
		&version.Version,
		&version.AdvisorRuntimeID,
		&version.Status,
		&proposalJSON,
		&version.PublishedAt,
	)
	if errors.Is(err, sql.ErrNoRows) {
		return PlanVersion{}, ErrPlanDraftNotFound
	}
	if err != nil {
		return PlanVersion{}, fmt.Errorf("get current plan version: %w", err)
	}
	if err := json.Unmarshal([]byte(proposalJSON), &version.Proposal); err != nil {
		return PlanVersion{}, fmt.Errorf("decode current plan version: %w", err)
	}
	return version, nil
}

func buildAdvisorPrompt(mission MissionDraft) string {
	var constraints strings.Builder
	for _, constraint := range mission.Constraints {
		fmt.Fprintf(&constraints, "- %s\n", constraint)
	}
	var requirements strings.Builder
	for _, requirement := range mission.CompletionRequirements {
		fmt.Fprintf(&requirements, "- %s: %s\n", requirement.ID, requirement.Description)
	}
	return fmt.Sprintf(`你是 Collie 的参谋 Agent，只能生成结构化建议，无权发布计划、启动任务、降低验收要求或宣布目标完成。

目标：%s
目标结果：%s
范围：%s
约束：
%s
完成要求：
%s
请只返回一个 JSON 对象，字段为 summary、stages、acceptance_plan。
每个 stage 包含 id、title、objective、tasks；每个 task 包含 id、title、objective、role、depends_on。
role 只能是 research、design、implementation、verification、review。
acceptance_plan.checks 必须逐条覆盖上述完成要求 ID，包含 verification_method 与 required_evidence。
acceptance_plan.gates 必须包含且仅包含一个 final=true 的最终人工验收点。`,
		mission.Title,
		mission.Objective,
		mission.Scope,
		constraints.String(),
		requirements.String(),
	)
}

func validatePlanProposal(proposal PlanProposal, mission MissionDraft) error {
	if strings.TrimSpace(proposal.Summary) == "" || len(proposal.Stages) == 0 {
		return errors.New("plan proposal requires summary and stages")
	}
	stageIDs := make(map[string]struct{}, len(proposal.Stages))
	taskIDs := map[string]struct{}{}
	roles := map[string]struct{}{
		"research": {}, "design": {}, "implementation": {},
		"verification": {}, "review": {},
	}
	for _, stage := range proposal.Stages {
		if !planIdentityPattern.MatchString(stage.ID) ||
			stage.Title == "" ||
			stage.Objective == "" ||
			len(stage.Tasks) == 0 {
			return errors.New("each stage requires identity, content, and tasks")
		}
		if _, exists := stageIDs[stage.ID]; exists {
			return fmt.Errorf("duplicate stage %q", stage.ID)
		}
		stageIDs[stage.ID] = struct{}{}
		for _, task := range stage.Tasks {
			if !planIdentityPattern.MatchString(task.ID) ||
				task.Title == "" ||
				task.Objective == "" {
				return errors.New("each task requires identity and content")
			}
			if _, valid := roles[task.Role]; !valid {
				return fmt.Errorf("task %q has unsupported role %q", task.ID, task.Role)
			}
			if _, exists := taskIDs[task.ID]; exists {
				return fmt.Errorf("duplicate task %q", task.ID)
			}
			taskIDs[task.ID] = struct{}{}
		}
	}
	if hasDependencyCycle(proposal.Stages) {
		return errors.New("plan proposal contains a task dependency cycle")
	}
	for _, stage := range proposal.Stages {
		for _, task := range stage.Tasks {
			for _, dependency := range task.DependsOn {
				if dependency == task.ID {
					return fmt.Errorf("task %q depends on itself", task.ID)
				}
				if _, exists := taskIDs[dependency]; !exists {
					return fmt.Errorf("task %q has unknown dependency %q", task.ID, dependency)
				}
			}
		}
	}

	required := make(map[string]struct{}, len(mission.CompletionRequirements))
	for _, requirement := range mission.CompletionRequirements {
		required[requirement.ID] = struct{}{}
	}
	covered := map[string]struct{}{}
	for _, check := range proposal.AcceptancePlan.Checks {
		if _, exists := required[check.RequirementID]; !exists {
			return fmt.Errorf("acceptance check has unknown requirement %q", check.RequirementID)
		}
		if _, exists := covered[check.RequirementID]; exists {
			return fmt.Errorf("requirement %q is covered more than once", check.RequirementID)
		}
		if check.VerificationMethod == "" || check.RequiredEvidence == "" {
			return fmt.Errorf("requirement %q has incomplete acceptance check", check.RequirementID)
		}
		covered[check.RequirementID] = struct{}{}
	}
	if len(covered) != len(required) {
		return errors.New("acceptance plan does not cover every completion requirement")
	}

	finalGates := 0
	for _, gate := range proposal.AcceptancePlan.Gates {
		if !planIdentityPattern.MatchString(gate.ID) ||
			gate.Title == "" ||
			gate.Approver == "" {
			return errors.New("each milestone gate requires identity, title, and approver")
		}
		if _, exists := stageIDs[gate.AfterStageID]; !exists {
			return fmt.Errorf("milestone gate %q has unknown stage", gate.ID)
		}
		if gate.Final {
			finalGates++
		}
	}
	if finalGates != 1 {
		return errors.New("acceptance plan requires exactly one final milestone gate")
	}
	return nil
}

var planIdentityPattern = regexp.MustCompile(`^[A-Za-z0-9][A-Za-z0-9._-]{0,127}$`)

func hasDependencyCycle(stages []PlanStage) bool {
	dependencies := map[string][]string{}
	for _, stage := range stages {
		for _, task := range stage.Tasks {
			dependencies[task.ID] = task.DependsOn
		}
	}
	const (
		unvisited = iota
		visiting
		visited
	)
	state := map[string]int{}
	var visit func(string) bool
	visit = func(taskID string) bool {
		switch state[taskID] {
		case visiting:
			return true
		case visited:
			return false
		}
		state[taskID] = visiting
		for _, dependency := range dependencies[taskID] {
			if visit(dependency) {
				return true
			}
		}
		state[taskID] = visited
		return false
	}
	for taskID := range dependencies {
		if visit(taskID) {
			return true
		}
	}
	return false
}
