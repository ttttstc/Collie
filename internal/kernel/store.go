package kernel

import (
	"database/sql"
	"fmt"
	"os"
	"path/filepath"

	_ "modernc.org/sqlite"
)

// Settings contains desktop behavior persisted by the Kernel.
type Settings struct {
	Language                string `json:"language"`
	StopKernelOnExit        bool   `json:"stop_kernel_on_exit"`
	DefaultAdvisorRuntimeID string `json:"default_advisor_runtime_id"`
	MultiCABaseURL          string `json:"multica_base_url"`
	MultiCAWorkspaceSlug    string `json:"multica_workspace_slug"`
	MultiCATokenEnv         string `json:"multica_token_env"`
	MultiCAMockEnabled      bool   `json:"multica_mock_enabled"`
}

// Store owns Collie's local SQLite connection.
type Store struct {
	db *sql.DB
}

// OpenStore opens the local database and applies the minimal Kernel schema.
func OpenStore(path string) (*Store, error) {
	if path == "" {
		return nil, fmt.Errorf("database path is required")
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return nil, fmt.Errorf("create database directory: %w", err)
	}
	db, err := sql.Open("sqlite", path)
	if err != nil {
		return nil, fmt.Errorf("open database: %w", err)
	}
	db.SetMaxOpenConns(1)
	store := &Store{db: db}
	if err := store.initialize(); err != nil {
		db.Close()
		return nil, err
	}
	if err := store.recoverInterruptedRuns(); err != nil {
		db.Close()
		return nil, err
	}
	return store, nil
}

// Close releases the database connection.
func (s *Store) Close() error {
	if s == nil || s.db == nil {
		return nil
	}
	return s.db.Close()
}

func (s *Store) initialize() error {
	statements := []string{
		`PRAGMA foreign_keys = ON`,
		`PRAGMA journal_mode = WAL`,
		`CREATE TABLE IF NOT EXISTS app_settings (
			id INTEGER PRIMARY KEY CHECK (id = 1),
			language TEXT NOT NULL,
			stop_kernel_on_exit INTEGER NOT NULL
		)`,
		`INSERT OR IGNORE INTO app_settings (id, language, stop_kernel_on_exit)
		 VALUES (1, 'zh-CN', 0)`,
		`CREATE TABLE IF NOT EXISTS app_preferences (
			key TEXT PRIMARY KEY,
			value TEXT NOT NULL
		)`,
		`INSERT OR IGNORE INTO app_preferences (key, value)
		 VALUES ('default_advisor_runtime_id', 'codex-default')`,
		`INSERT OR IGNORE INTO app_preferences (key, value)
		 VALUES ('multica_base_url', '')`,
		`INSERT OR IGNORE INTO app_preferences (key, value)
		 VALUES ('multica_workspace_slug', '')`,
		`INSERT OR IGNORE INTO app_preferences (key, value)
		 VALUES ('multica_token_env', 'MULTICA_TOKEN')`,
		`INSERT OR IGNORE INTO app_preferences (key, value)
		 VALUES ('multica_mock_enabled', '0')`,
		`CREATE TABLE IF NOT EXISTS kernel_meta (
			key TEXT PRIMARY KEY,
			value INTEGER NOT NULL
		)`,
		`INSERT OR IGNORE INTO kernel_meta (key, value) VALUES ('launch_count', 0)`,
		`UPDATE kernel_meta SET value = value + 1 WHERE key = 'launch_count'`,
		`CREATE TABLE IF NOT EXISTS missions (
			id TEXT PRIMARY KEY,
			title TEXT NOT NULL,
			objective TEXT NOT NULL,
			scope TEXT NOT NULL,
			status TEXT NOT NULL,
			data_origin TEXT NOT NULL DEFAULT 'formal',
			created_at TEXT NOT NULL,
			updated_at TEXT NOT NULL
		)`,
		`CREATE TABLE IF NOT EXISTS mission_constraints (
			mission_id TEXT NOT NULL REFERENCES missions(id) ON DELETE CASCADE,
			position INTEGER NOT NULL,
			description TEXT NOT NULL,
			PRIMARY KEY (mission_id, position)
		)`,
		`CREATE TABLE IF NOT EXISTS completion_requirements (
			id TEXT PRIMARY KEY,
			mission_id TEXT NOT NULL REFERENCES missions(id) ON DELETE CASCADE,
			position INTEGER NOT NULL,
			description TEXT NOT NULL,
			UNIQUE (mission_id, position)
		)`,
		`CREATE TABLE IF NOT EXISTS mission_events (
			id TEXT PRIMARY KEY,
			mission_id TEXT NOT NULL REFERENCES missions(id) ON DELETE CASCADE,
			event_type TEXT NOT NULL,
			summary TEXT NOT NULL,
			occurred_at TEXT NOT NULL
		)`,
		`CREATE INDEX IF NOT EXISTS mission_events_timeline
		 ON mission_events (mission_id, occurred_at)`,
		`CREATE TABLE IF NOT EXISTS runtime_profiles (
			id TEXT PRIMARY KEY,
			display_name TEXT NOT NULL,
			protocol_family TEXT NOT NULL,
			command_name TEXT NOT NULL,
			path_override TEXT NOT NULL,
			fixed_args_json TEXT NOT NULL,
			enabled INTEGER NOT NULL
		)`,
		`INSERT OR IGNORE INTO runtime_profiles
		 (id, display_name, protocol_family, command_name, path_override, fixed_args_json, enabled)
		 VALUES ('claude-default', 'Claude Code', 'claude', 'claude', '', '[]', 1)`,
		`INSERT OR IGNORE INTO runtime_profiles
		 (id, display_name, protocol_family, command_name, path_override, fixed_args_json, enabled)
		 VALUES ('codex-default', 'Codex CLI', 'codex', 'codex', '', '[]', 1)`,
		`INSERT OR IGNORE INTO runtime_profiles
		 (id, display_name, protocol_family, command_name, path_override, fixed_args_json, enabled)
		 VALUES ('multica-external', 'MultiCA 外部连接', 'multica', '', '', '[]', 1)`,
		`CREATE TABLE IF NOT EXISTS mission_advisor_preferences (
			mission_id TEXT PRIMARY KEY REFERENCES missions(id) ON DELETE CASCADE,
			runtime_id TEXT NOT NULL REFERENCES runtime_profiles(id)
		)`,
		`CREATE TABLE IF NOT EXISTS plan_drafts (
			mission_id TEXT PRIMARY KEY REFERENCES missions(id) ON DELETE CASCADE,
			id TEXT NOT NULL UNIQUE,
			advisor_runtime_id TEXT NOT NULL REFERENCES runtime_profiles(id),
			proposal_json TEXT NOT NULL,
			status TEXT NOT NULL,
			created_at TEXT NOT NULL,
			updated_at TEXT NOT NULL
		)`,
		`CREATE TABLE IF NOT EXISTS plan_versions (
			id TEXT PRIMARY KEY,
			mission_id TEXT NOT NULL REFERENCES missions(id) ON DELETE CASCADE,
			version INTEGER NOT NULL,
			advisor_runtime_id TEXT NOT NULL REFERENCES runtime_profiles(id),
			proposal_json TEXT NOT NULL,
			status TEXT NOT NULL,
			published_at TEXT NOT NULL,
			UNIQUE (mission_id, version)
		)`,
		`CREATE TABLE IF NOT EXISTS tasks (
			id TEXT PRIMARY KEY,
			mission_id TEXT NOT NULL REFERENCES missions(id) ON DELETE CASCADE,
			plan_id TEXT NOT NULL REFERENCES plan_versions(id),
			plan_version INTEGER NOT NULL,
			logical_id TEXT NOT NULL DEFAULT '',
			stage_id TEXT NOT NULL,
			stage_position INTEGER NOT NULL,
			task_position INTEGER NOT NULL,
			title TEXT NOT NULL,
			objective TEXT NOT NULL,
			role TEXT NOT NULL,
			depends_on_json TEXT NOT NULL,
			status TEXT NOT NULL,
			revision INTEGER NOT NULL,
			current INTEGER NOT NULL DEFAULT 1
		)`,
		`CREATE INDEX IF NOT EXISTS tasks_mission_order
		 ON tasks (mission_id, stage_position, task_position)`,
		`CREATE TABLE IF NOT EXISTS execution_bindings (
			id TEXT PRIMARY KEY,
			task_id TEXT NOT NULL REFERENCES tasks(id),
			executor_type TEXT NOT NULL,
			runtime_id TEXT NOT NULL REFERENCES runtime_profiles(id),
			workspace TEXT NOT NULL,
			model TEXT NOT NULL DEFAULT '',
			thinking_level TEXT NOT NULL DEFAULT '',
			created_at TEXT NOT NULL
		)`,
		`CREATE TABLE IF NOT EXISTS runs (
			id TEXT PRIMARY KEY,
			mission_id TEXT NOT NULL REFERENCES missions(id),
			task_id TEXT NOT NULL REFERENCES tasks(id),
			binding_id TEXT NOT NULL REFERENCES execution_bindings(id),
			attempt INTEGER NOT NULL,
			status TEXT NOT NULL,
			progress_summary TEXT NOT NULL,
			current_activity TEXT NOT NULL,
			last_activity_at TEXT NOT NULL,
			session_id TEXT NOT NULL,
			report_json TEXT,
			error TEXT NOT NULL,
			started_at TEXT NOT NULL,
			finished_at TEXT
		)`,
		`CREATE INDEX IF NOT EXISTS runs_mission_timeline
		 ON runs (mission_id, started_at, id)`,
		`CREATE TABLE IF NOT EXISTS interventions (
			id TEXT PRIMARY KEY,
			mission_id TEXT NOT NULL REFERENCES missions(id),
			task_id TEXT NOT NULL REFERENCES tasks(id),
			run_id TEXT NOT NULL REFERENCES runs(id),
			kind TEXT NOT NULL,
			status TEXT NOT NULL,
			detail TEXT NOT NULL,
			created_at TEXT NOT NULL,
			resolved_at TEXT
		)`,
		`CREATE INDEX IF NOT EXISTS interventions_mission_open
		 ON interventions (mission_id, status, created_at)`,
		`CREATE TABLE IF NOT EXISTS execution_workpads (
			task_id TEXT PRIMARY KEY REFERENCES tasks(id) ON DELETE CASCADE,
			steps_json TEXT NOT NULL,
			verification_progress_json TEXT NOT NULL,
			notes_json TEXT NOT NULL,
			confusions_json TEXT NOT NULL,
			handoff_summary TEXT NOT NULL,
			source_run_id TEXT NOT NULL,
			source_binding_id TEXT NOT NULL,
			revision INTEGER NOT NULL,
			updated_at TEXT NOT NULL
		)`,
		`INSERT OR IGNORE INTO execution_workpads
		 (task_id, steps_json, verification_progress_json, notes_json,
		  confusions_json, handoff_summary, source_run_id, source_binding_id,
		  revision, updated_at)
		 SELECT id, '[]', '[]', '[]', '[]', '', '', '', 1,
		        strftime('%Y-%m-%dT%H:%M:%fZ', 'now')
		 FROM tasks`,
		`CREATE TABLE IF NOT EXISTS evidence_references (
			id TEXT PRIMARY KEY,
			mission_id TEXT NOT NULL REFERENCES missions(id) ON DELETE CASCADE,
			task_id TEXT NOT NULL REFERENCES tasks(id) ON DELETE CASCADE,
			run_id TEXT NOT NULL DEFAULT '',
			requirement_id TEXT NOT NULL REFERENCES completion_requirements(id),
			source_type TEXT NOT NULL,
			external_uri TEXT NOT NULL,
			external_ref TEXT NOT NULL,
			summary TEXT NOT NULL,
			validation_status TEXT NOT NULL,
			reassessment_status TEXT NOT NULL DEFAULT 'valid',
			snapshot_json TEXT NOT NULL,
			collected_at TEXT NOT NULL
		)`,
		`CREATE INDEX IF NOT EXISTS evidence_mission_requirement
		 ON evidence_references (mission_id, requirement_id, collected_at)`,
		`CREATE TABLE IF NOT EXISTS milestone_gates (
			id TEXT PRIMARY KEY,
			mission_id TEXT NOT NULL REFERENCES missions(id) ON DELETE CASCADE,
			plan_id TEXT NOT NULL REFERENCES plan_versions(id) ON DELETE CASCADE,
			plan_version INTEGER NOT NULL,
			title TEXT NOT NULL,
			after_stage_id TEXT NOT NULL,
			approver TEXT NOT NULL,
			final INTEGER NOT NULL,
			status TEXT NOT NULL,
			created_at TEXT NOT NULL,
			updated_at TEXT NOT NULL
		)`,
		`CREATE INDEX IF NOT EXISTS gates_mission_order
		 ON milestone_gates (mission_id, final, created_at)`,
		`INSERT OR IGNORE INTO milestone_gates
		 (id, mission_id, plan_id, plan_version, title, after_stage_id,
		  approver, final, status, created_at, updated_at)
		 SELECT p.id || '__' || json_extract(g.value, '$.id'),
		        p.mission_id, p.id, p.version,
		        json_extract(g.value, '$.title'),
		        json_extract(g.value, '$.after_stage_id'),
		        json_extract(g.value, '$.approver'),
		        json_extract(g.value, '$.final'),
		        'pending', p.published_at, p.published_at
		 FROM plan_versions p,
		      json_each(p.proposal_json, '$.acceptance_plan.gates') g`,
		`CREATE TABLE IF NOT EXISTS gate_decisions (
			id TEXT PRIMARY KEY,
			gate_id TEXT NOT NULL REFERENCES milestone_gates(id) ON DELETE CASCADE,
			decision TEXT NOT NULL,
			note TEXT NOT NULL,
			actor TEXT NOT NULL,
			mock INTEGER NOT NULL,
			decided_at TEXT NOT NULL
		)`,
		`CREATE TABLE IF NOT EXISTS change_proposals (
			id TEXT PRIMARY KEY,
			mission_id TEXT NOT NULL REFERENCES missions(id) ON DELETE CASCADE,
			base_plan_id TEXT NOT NULL REFERENCES plan_versions(id),
			base_plan_version INTEGER NOT NULL,
			advisor_runtime_id TEXT NOT NULL REFERENCES runtime_profiles(id),
			reason TEXT NOT NULL,
			level TEXT NOT NULL,
			proposal_json TEXT NOT NULL,
			approval_status TEXT NOT NULL,
			approved_by TEXT NOT NULL,
			created_at TEXT NOT NULL,
			decided_at TEXT NOT NULL
		)`,
		`CREATE INDEX IF NOT EXISTS change_proposals_mission
		 ON change_proposals (mission_id, created_at)`,
		`CREATE TABLE IF NOT EXISTS task_change_relations (
			id TEXT PRIMARY KEY,
			change_proposal_id TEXT NOT NULL REFERENCES change_proposals(id),
			old_task_id TEXT NOT NULL REFERENCES tasks(id),
			new_task_id TEXT NOT NULL DEFAULT '',
			relation_type TEXT NOT NULL,
			reason TEXT NOT NULL
		)`,
		`CREATE TABLE IF NOT EXISTS completion_reports (
			mission_id TEXT PRIMARY KEY REFERENCES missions(id) ON DELETE CASCADE,
			report_json TEXT NOT NULL,
			generated_at TEXT NOT NULL
		)`,
		`CREATE TABLE IF NOT EXISTS demo_bootstraps (
			id TEXT PRIMARY KEY,
			mission_id TEXT NOT NULL UNIQUE REFERENCES missions(id) ON DELETE CASCADE,
			source TEXT NOT NULL,
			status TEXT NOT NULL,
			injections_json TEXT NOT NULL,
			loaded_at TEXT NOT NULL
		)`,
	}
	for _, statement := range statements {
		if _, err := s.db.Exec(statement); err != nil {
			return fmt.Errorf("initialize database: %w", err)
		}
	}
	if err := s.ensureColumn(
		"execution_bindings",
		"model",
		"TEXT NOT NULL DEFAULT ''",
	); err != nil {
		return err
	}
	if err := s.ensureColumn("tasks", "current", "INTEGER NOT NULL DEFAULT 1"); err != nil {
		return err
	}
	if err := s.ensureColumn(
		"missions",
		"data_origin",
		"TEXT NOT NULL DEFAULT 'formal'",
	); err != nil {
		return err
	}
	if err := s.ensureColumn("tasks", "logical_id", "TEXT NOT NULL DEFAULT ''"); err != nil {
		return err
	}
	if _, err := s.db.Exec(
		`UPDATE tasks
		 SET logical_id = substr(id, instr(id, '__') + 2)
		 WHERE logical_id = '' AND instr(id, '__') > 0`,
	); err != nil {
		return fmt.Errorf("backfill task logical identity: %w", err)
	}
	if err := s.ensureColumn(
		"evidence_references",
		"reassessment_status",
		"TEXT NOT NULL DEFAULT 'valid'",
	); err != nil {
		return err
	}
	if err := s.ensureColumn(
		"execution_bindings",
		"thinking_level",
		"TEXT NOT NULL DEFAULT ''",
	); err != nil {
		return err
	}
	if err := s.ensureColumn(
		"execution_bindings",
		"executor_id",
		"TEXT NOT NULL DEFAULT ''",
	); err != nil {
		return err
	}
	if err := s.ensureColumn(
		"runs",
		"external_task_id",
		"TEXT NOT NULL DEFAULT ''",
	); err != nil {
		return err
	}
	if err := s.ensureColumn(
		"runs",
		"external_issue_id",
		"TEXT NOT NULL DEFAULT ''",
	); err != nil {
		return err
	}
	return nil
}

func (s *Store) ensureColumn(table, column, definition string) error {
	rows, err := s.db.Query("PRAGMA table_info(" + table + ")")
	if err != nil {
		return fmt.Errorf("inspect %s schema: %w", table, err)
	}
	found := false
	for rows.Next() {
		var position, required, primaryKey int
		var name, columnType string
		var defaultValue any
		if err := rows.Scan(
			&position,
			&name,
			&columnType,
			&required,
			&defaultValue,
			&primaryKey,
		); err != nil {
			rows.Close()
			return fmt.Errorf("scan %s schema: %w", table, err)
		}
		found = found || name == column
	}
	if err := rows.Close(); err != nil {
		return fmt.Errorf("close %s schema: %w", table, err)
	}
	if found {
		return nil
	}
	if _, err := s.db.Exec(
		"ALTER TABLE " + table + " ADD COLUMN " + column + " " + definition,
	); err != nil {
		return fmt.Errorf("add %s.%s: %w", table, column, err)
	}
	return nil
}

func (s *Store) Settings() (Settings, error) {
	var settings Settings
	var stopKernelOnExit int
	err := s.db.QueryRow(
		`SELECT language, stop_kernel_on_exit FROM app_settings WHERE id = 1`,
	).Scan(&settings.Language, &stopKernelOnExit)
	if err != nil {
		return Settings{}, fmt.Errorf("read settings: %w", err)
	}
	settings.StopKernelOnExit = stopKernelOnExit != 0
	if err := s.db.QueryRow(
		`SELECT value FROM app_preferences WHERE key = 'default_advisor_runtime_id'`,
	).Scan(&settings.DefaultAdvisorRuntimeID); err != nil {
		return Settings{}, fmt.Errorf("read default advisor runtime: %w", err)
	}
	preferences := []struct {
		key    string
		target *string
	}{
		{"multica_base_url", &settings.MultiCABaseURL},
		{"multica_workspace_slug", &settings.MultiCAWorkspaceSlug},
		{"multica_token_env", &settings.MultiCATokenEnv},
	}
	for _, preference := range preferences {
		if err := s.db.QueryRow(
			`SELECT value FROM app_preferences WHERE key = ?`,
			preference.key,
		).Scan(preference.target); err != nil {
			return Settings{}, fmt.Errorf("read %s: %w", preference.key, err)
		}
	}
	var mockEnabled string
	if err := s.db.QueryRow(
		`SELECT value FROM app_preferences WHERE key = 'multica_mock_enabled'`,
	).Scan(&mockEnabled); err != nil {
		return Settings{}, fmt.Errorf("read multica_mock_enabled: %w", err)
	}
	settings.MultiCAMockEnabled = mockEnabled == "1"
	return settings, nil
}

func (s *Store) UpdateSettings(settings Settings) error {
	stopKernelOnExit := 0
	if settings.StopKernelOnExit {
		stopKernelOnExit = 1
	}
	transaction, err := s.db.Begin()
	if err != nil {
		return fmt.Errorf("begin settings update: %w", err)
	}
	defer transaction.Rollback()
	if _, err := transaction.Exec(
		`UPDATE app_settings
		 SET language = ?, stop_kernel_on_exit = ?
		 WHERE id = 1`,
		settings.Language,
		stopKernelOnExit,
	); err != nil {
		return fmt.Errorf("update settings: %w", err)
	}
	if _, err := transaction.Exec(
		`UPDATE app_preferences SET value = ?
		 WHERE key = 'default_advisor_runtime_id'`,
		settings.DefaultAdvisorRuntimeID,
	); err != nil {
		return fmt.Errorf("update default advisor runtime: %w", err)
	}
	preferences := map[string]string{
		"multica_base_url":       settings.MultiCABaseURL,
		"multica_workspace_slug": settings.MultiCAWorkspaceSlug,
		"multica_token_env":      settings.MultiCATokenEnv,
		"multica_mock_enabled":   "0",
	}
	if settings.MultiCAMockEnabled {
		preferences["multica_mock_enabled"] = "1"
	}
	for key, value := range preferences {
		if _, err := transaction.Exec(
			`UPDATE app_preferences SET value = ? WHERE key = ?`,
			value,
			key,
		); err != nil {
			return fmt.Errorf("update %s: %w", key, err)
		}
	}
	if err := transaction.Commit(); err != nil {
		return fmt.Errorf("commit settings update: %w", err)
	}
	return nil
}

func (s *Store) LaunchCount() (int, error) {
	var count int
	if err := s.db.QueryRow(
		`SELECT value FROM kernel_meta WHERE key = 'launch_count'`,
	).Scan(&count); err != nil {
		return 0, fmt.Errorf("read launch count: %w", err)
	}
	return count, nil
}
