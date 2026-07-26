package kernel

import (
	"crypto/rand"
	"database/sql"
	"encoding/hex"
	"errors"
	"fmt"
	"time"
)

// ErrMissionNotFound is returned when a Mission identity is unknown.
var ErrMissionNotFound = errors.New("mission not found")

// CompletionRequirement is a stable result commitment owned by a Mission.
type CompletionRequirement struct {
	ID          string `json:"id"`
	Description string `json:"description"`
}

// MissionDraft is the editable Mission state before a Plan is published.
type MissionDraft struct {
	ID                     string                  `json:"id"`
	Title                  string                  `json:"title"`
	Objective              string                  `json:"objective"`
	Scope                  string                  `json:"scope"`
	Constraints            []string                `json:"constraints"`
	CompletionRequirements []CompletionRequirement `json:"completion_requirements"`
	AdvisorRuntimeID       string                  `json:"advisor_runtime_id,omitempty"`
	Status                 string                  `json:"status"`
	DataOrigin             string                  `json:"data_origin"`
	CreatedAt              string                  `json:"created_at"`
	UpdatedAt              string                  `json:"updated_at"`
}

// MissionDraftInput is the user-owned content accepted when creating a draft.
type MissionDraftInput struct {
	Title                  string   `json:"title"`
	Objective              string   `json:"objective"`
	Scope                  string   `json:"scope"`
	Constraints            []string `json:"constraints"`
	CompletionRequirements []string `json:"completion_requirements"`
}

// MissionEvent is one immutable audit fact in a Mission timeline.
type MissionEvent struct {
	ID         string `json:"id"`
	MissionID  string `json:"mission_id"`
	Type       string `json:"type"`
	Summary    string `json:"summary"`
	OccurredAt string `json:"occurred_at"`
}

// CreateMissionDraft persists one Mission and its stable completion requirements.
func (s *Store) CreateMissionDraft(input MissionDraftInput) (MissionDraft, error) {
	now := time.Now().UTC().Format(time.RFC3339Nano)
	missionID, err := newID("mission")
	if err != nil {
		return MissionDraft{}, err
	}
	mission := MissionDraft{
		ID:          missionID,
		Title:       input.Title,
		Objective:   input.Objective,
		Scope:       input.Scope,
		Constraints: append([]string(nil), input.Constraints...),
		Status:      "draft",
		DataOrigin:  "formal",
		CreatedAt:   now,
		UpdatedAt:   now,
	}
	for _, description := range input.CompletionRequirements {
		requirementID, err := newID("requirement")
		if err != nil {
			return MissionDraft{}, err
		}
		mission.CompletionRequirements = append(mission.CompletionRequirements, CompletionRequirement{
			ID:          requirementID,
			Description: description,
		})
	}

	transaction, err := s.db.Begin()
	if err != nil {
		return MissionDraft{}, fmt.Errorf("begin mission creation: %w", err)
	}
	defer transaction.Rollback()
	if _, err := transaction.Exec(
		`INSERT INTO missions
		 (id, title, objective, scope, status, data_origin, created_at, updated_at)
		 VALUES (?, ?, ?, ?, ?, ?, ?, ?)`,
		mission.ID,
		mission.Title,
		mission.Objective,
		mission.Scope,
		mission.Status,
		mission.DataOrigin,
		mission.CreatedAt,
		mission.UpdatedAt,
	); err != nil {
		return MissionDraft{}, fmt.Errorf("create mission: %w", err)
	}
	for position, constraint := range mission.Constraints {
		if _, err := transaction.Exec(
			`INSERT INTO mission_constraints (mission_id, position, description) VALUES (?, ?, ?)`,
			mission.ID,
			position,
			constraint,
		); err != nil {
			return MissionDraft{}, fmt.Errorf("create mission constraint: %w", err)
		}
	}
	for position, requirement := range mission.CompletionRequirements {
		if _, err := transaction.Exec(
			`INSERT INTO completion_requirements (id, mission_id, position, description)
			 VALUES (?, ?, ?, ?)`,
			requirement.ID,
			mission.ID,
			position,
			requirement.Description,
		); err != nil {
			return MissionDraft{}, fmt.Errorf("create completion requirement: %w", err)
		}
	}
	if err := appendMissionEvent(
		transaction,
		mission.ID,
		"mission.created",
		"创建目标草稿",
		mission.CreatedAt,
	); err != nil {
		return MissionDraft{}, err
	}
	if err := transaction.Commit(); err != nil {
		return MissionDraft{}, fmt.Errorf("commit mission creation: %w", err)
	}
	return mission, nil
}

// GetMissionDraft returns one current Mission draft.
func (s *Store) GetMissionDraft(id string) (MissionDraft, error) {
	var mission MissionDraft
	err := s.db.QueryRow(
		`SELECT id, title, objective, scope, status, data_origin, created_at, updated_at
		 FROM missions WHERE id = ?`,
		id,
	).Scan(
		&mission.ID,
		&mission.Title,
		&mission.Objective,
		&mission.Scope,
		&mission.Status,
		&mission.DataOrigin,
		&mission.CreatedAt,
		&mission.UpdatedAt,
	)
	if errors.Is(err, sql.ErrNoRows) {
		return MissionDraft{}, ErrMissionNotFound
	}
	if err != nil {
		return MissionDraft{}, fmt.Errorf("get mission: %w", err)
	}
	if err := s.loadMissionDetails(&mission); err != nil {
		return MissionDraft{}, err
	}
	return mission, nil
}

// UpdateMissionDraft replaces user-editable content while the Mission is a draft.
func (s *Store) UpdateMissionDraft(id string, input MissionDraftInput) (MissionDraft, error) {
	mission, err := s.GetMissionDraft(id)
	if err != nil {
		return MissionDraft{}, err
	}
	mission.Title = input.Title
	mission.Objective = input.Objective
	mission.Scope = input.Scope
	mission.Constraints = append([]string(nil), input.Constraints...)
	mission.CompletionRequirements = []CompletionRequirement{}
	mission.UpdatedAt = time.Now().UTC().Format(time.RFC3339Nano)
	for _, description := range input.CompletionRequirements {
		requirementID, err := newID("requirement")
		if err != nil {
			return MissionDraft{}, err
		}
		mission.CompletionRequirements = append(mission.CompletionRequirements, CompletionRequirement{
			ID:          requirementID,
			Description: description,
		})
	}

	transaction, err := s.db.Begin()
	if err != nil {
		return MissionDraft{}, fmt.Errorf("begin mission update: %w", err)
	}
	defer transaction.Rollback()
	result, err := transaction.Exec(
		`UPDATE missions
		 SET title = ?, objective = ?, scope = ?, updated_at = ?
		 WHERE id = ? AND status = 'draft'`,
		mission.Title,
		mission.Objective,
		mission.Scope,
		mission.UpdatedAt,
		mission.ID,
	)
	if err != nil {
		return MissionDraft{}, fmt.Errorf("update mission: %w", err)
	}
	affected, err := result.RowsAffected()
	if err != nil {
		return MissionDraft{}, fmt.Errorf("read mission update result: %w", err)
	}
	if affected == 0 {
		return MissionDraft{}, ErrMissionNotFound
	}
	if _, err := transaction.Exec(
		`DELETE FROM mission_constraints WHERE mission_id = ?`,
		mission.ID,
	); err != nil {
		return MissionDraft{}, fmt.Errorf("replace mission constraints: %w", err)
	}
	if _, err := transaction.Exec(
		`DELETE FROM completion_requirements WHERE mission_id = ?`,
		mission.ID,
	); err != nil {
		return MissionDraft{}, fmt.Errorf("replace completion requirements: %w", err)
	}
	for position, constraint := range mission.Constraints {
		if _, err := transaction.Exec(
			`INSERT INTO mission_constraints (mission_id, position, description) VALUES (?, ?, ?)`,
			mission.ID,
			position,
			constraint,
		); err != nil {
			return MissionDraft{}, fmt.Errorf("update mission constraint: %w", err)
		}
	}
	for position, requirement := range mission.CompletionRequirements {
		if _, err := transaction.Exec(
			`INSERT INTO completion_requirements (id, mission_id, position, description)
			 VALUES (?, ?, ?, ?)`,
			requirement.ID,
			mission.ID,
			position,
			requirement.Description,
		); err != nil {
			return MissionDraft{}, fmt.Errorf("update completion requirement: %w", err)
		}
	}
	if err := appendMissionEvent(
		transaction,
		mission.ID,
		"mission.updated",
		"更新目标草稿",
		mission.UpdatedAt,
	); err != nil {
		return MissionDraft{}, err
	}
	if err := transaction.Commit(); err != nil {
		return MissionDraft{}, fmt.Errorf("commit mission update: %w", err)
	}
	return mission, nil
}

// ListMissionDrafts returns current drafts with their complete user-owned content.
func (s *Store) ListMissionDrafts() ([]MissionDraft, error) {
	rows, err := s.db.Query(
		`SELECT id, title, objective, scope, status, data_origin, created_at, updated_at
		 FROM missions
		 ORDER BY updated_at DESC, id`,
	)
	if err != nil {
		return nil, fmt.Errorf("list missions: %w", err)
	}
	var missions []MissionDraft
	for rows.Next() {
		var mission MissionDraft
		if err := rows.Scan(
			&mission.ID,
			&mission.Title,
			&mission.Objective,
			&mission.Scope,
			&mission.Status,
			&mission.DataOrigin,
			&mission.CreatedAt,
			&mission.UpdatedAt,
		); err != nil {
			rows.Close()
			return nil, fmt.Errorf("scan mission: %w", err)
		}
		missions = append(missions, mission)
	}
	if err := rows.Close(); err != nil {
		return nil, fmt.Errorf("close mission rows: %w", err)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate missions: %w", err)
	}
	for index := range missions {
		if err := s.loadMissionDetails(&missions[index]); err != nil {
			return nil, err
		}
	}
	if missions == nil {
		missions = []MissionDraft{}
	}
	return missions, nil
}

// ListMissionEvents returns the append-only timeline for one Mission.
func (s *Store) ListMissionEvents(missionID string) ([]MissionEvent, error) {
	rows, err := s.db.Query(
		`SELECT id, mission_id, event_type, summary, occurred_at
		 FROM mission_events
		 WHERE mission_id = ?
		 ORDER BY occurred_at, rowid`,
		missionID,
	)
	if err != nil {
		return nil, fmt.Errorf("list mission events: %w", err)
	}
	defer rows.Close()
	events := []MissionEvent{}
	for rows.Next() {
		var event MissionEvent
		if err := rows.Scan(
			&event.ID,
			&event.MissionID,
			&event.Type,
			&event.Summary,
			&event.OccurredAt,
		); err != nil {
			return nil, fmt.Errorf("scan mission event: %w", err)
		}
		events = append(events, event)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate mission events: %w", err)
	}
	return events, nil
}

func appendMissionEvent(
	transaction *sql.Tx,
	missionID string,
	eventType string,
	summary string,
	occurredAt string,
) error {
	eventID, err := newID("event")
	if err != nil {
		return err
	}
	if _, err := transaction.Exec(
		`INSERT INTO mission_events (id, mission_id, event_type, summary, occurred_at)
		 VALUES (?, ?, ?, ?, ?)`,
		eventID,
		missionID,
		eventType,
		summary,
		occurredAt,
	); err != nil {
		return fmt.Errorf("append mission event: %w", err)
	}
	return nil
}

func (s *Store) loadMissionDetails(mission *MissionDraft) error {
	mission.Constraints = []string{}
	rows, err := s.db.Query(
		`SELECT description FROM mission_constraints WHERE mission_id = ? ORDER BY position`,
		mission.ID,
	)
	if err != nil {
		return fmt.Errorf("list mission constraints: %w", err)
	}
	for rows.Next() {
		var constraint string
		if err := rows.Scan(&constraint); err != nil {
			rows.Close()
			return fmt.Errorf("scan mission constraint: %w", err)
		}
		mission.Constraints = append(mission.Constraints, constraint)
	}
	if err := rows.Close(); err != nil {
		return fmt.Errorf("close mission constraint rows: %w", err)
	}

	mission.CompletionRequirements = []CompletionRequirement{}
	rows, err = s.db.Query(
		`SELECT id, description FROM completion_requirements WHERE mission_id = ? ORDER BY position`,
		mission.ID,
	)
	if err != nil {
		return fmt.Errorf("list completion requirements: %w", err)
	}
	defer rows.Close()
	for rows.Next() {
		var requirement CompletionRequirement
		if err := rows.Scan(&requirement.ID, &requirement.Description); err != nil {
			return fmt.Errorf("scan completion requirement: %w", err)
		}
		mission.CompletionRequirements = append(mission.CompletionRequirements, requirement)
	}
	if err := rows.Err(); err != nil {
		return fmt.Errorf("iterate completion requirements: %w", err)
	}
	err = s.db.QueryRow(
		`SELECT runtime_id FROM mission_advisor_preferences WHERE mission_id = ?`,
		mission.ID,
	).Scan(&mission.AdvisorRuntimeID)
	if err != nil && !errors.Is(err, sql.ErrNoRows) {
		return fmt.Errorf("read mission advisor runtime: %w", err)
	}
	return nil
}

func newID(prefix string) (string, error) {
	var value [12]byte
	if _, err := rand.Read(value[:]); err != nil {
		return "", fmt.Errorf("create %s identity: %w", prefix, err)
	}
	return prefix + "_" + hex.EncodeToString(value[:]), nil
}
