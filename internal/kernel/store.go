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
	Language         string `json:"language"`
	StopKernelOnExit bool   `json:"stop_kernel_on_exit"`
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
	}
	for _, statement := range statements {
		if _, err := s.db.Exec(statement); err != nil {
			return fmt.Errorf("initialize database: %w", err)
		}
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
	return settings, nil
}

func (s *Store) UpdateSettings(settings Settings) error {
	stopKernelOnExit := 0
	if settings.StopKernelOnExit {
		stopKernelOnExit = 1
	}
	_, err := s.db.Exec(
		`UPDATE app_settings
		 SET language = ?, stop_kernel_on_exit = ?
		 WHERE id = 1`,
		settings.Language,
		stopKernelOnExit,
	)
	if err != nil {
		return fmt.Errorf("update settings: %w", err)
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
