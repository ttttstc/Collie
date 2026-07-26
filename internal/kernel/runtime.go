package kernel

import (
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"

	"github.com/ttttstc/Collie/internal/runtime/localcli"
)

// RuntimeProfile is one persisted local CLI configuration.
type RuntimeProfile struct {
	ID             string   `json:"id"`
	DisplayName    string   `json:"display_name"`
	ProtocolFamily string   `json:"protocol_family"`
	CommandName    string   `json:"command_name"`
	PathOverride   string   `json:"path_override"`
	FixedArgs      []string `json:"fixed_args"`
	Enabled        bool     `json:"enabled"`
	Available      bool     `json:"available"`
	Diagnostic     string   `json:"diagnostic"`
}

// RuntimeProfiles returns every configured local CLI with current availability.
func (s *Store) RuntimeProfiles() ([]RuntimeProfile, error) {
	rows, err := s.db.Query(
		`SELECT id, display_name, protocol_family, command_name, path_override,
		        fixed_args_json, enabled
		 FROM runtime_profiles ORDER BY display_name, id`,
	)
	if err != nil {
		return nil, fmt.Errorf("list runtime profiles: %w", err)
	}
	profiles := []RuntimeProfile{}
	for rows.Next() {
		var profile RuntimeProfile
		var fixedArgsJSON string
		var enabled int
		if err := rows.Scan(
			&profile.ID,
			&profile.DisplayName,
			&profile.ProtocolFamily,
			&profile.CommandName,
			&profile.PathOverride,
			&fixedArgsJSON,
			&enabled,
		); err != nil {
			rows.Close()
			return nil, fmt.Errorf("scan runtime profile: %w", err)
		}
		if err := json.Unmarshal([]byte(fixedArgsJSON), &profile.FixedArgs); err != nil {
			rows.Close()
			return nil, fmt.Errorf("decode runtime fixed args: %w", err)
		}
		profile.Enabled = enabled != 0
		diagnoseRuntimeProfile(&profile)
		profiles = append(profiles, profile)
	}
	if err := rows.Close(); err != nil {
		return nil, fmt.Errorf("close runtime profile rows: %w", err)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate runtime profiles: %w", err)
	}
	return profiles, nil
}

func diagnoseRuntimeProfile(profile *RuntimeProfile) {
	registry, err := localcli.NewRegistry([]localcli.Profile{{
		ID:             profile.ID,
		DisplayName:    profile.DisplayName,
		ProtocolFamily: profile.ProtocolFamily,
		CommandName:    profile.CommandName,
		PathOverride:   profile.PathOverride,
		FixedArgs:      profile.FixedArgs,
		Enabled:        profile.Enabled,
	}})
	if err == nil {
		_, err = registry.Resolve(profile.ID)
	}
	profile.Available = err == nil
	if err != nil {
		profile.Diagnostic = err.Error()
	}
}

// ErrRuntimeProfileNotFound is returned when a runtime selection is unknown.
var ErrRuntimeProfileNotFound = errors.New("runtime profile not found")

// RuntimeProfile returns one configured runtime.
func (s *Store) RuntimeProfile(id string) (RuntimeProfile, error) {
	var profile RuntimeProfile
	var fixedArgsJSON string
	var enabled int
	err := s.db.QueryRow(
		`SELECT id, display_name, protocol_family, command_name, path_override,
		        fixed_args_json, enabled
		 FROM runtime_profiles WHERE id = ?`,
		id,
	).Scan(
		&profile.ID,
		&profile.DisplayName,
		&profile.ProtocolFamily,
		&profile.CommandName,
		&profile.PathOverride,
		&fixedArgsJSON,
		&enabled,
	)
	if errors.Is(err, sql.ErrNoRows) {
		return RuntimeProfile{}, ErrRuntimeProfileNotFound
	}
	if err != nil {
		return RuntimeProfile{}, fmt.Errorf("get runtime profile: %w", err)
	}
	if err := json.Unmarshal([]byte(fixedArgsJSON), &profile.FixedArgs); err != nil {
		return RuntimeProfile{}, fmt.Errorf("decode runtime fixed args: %w", err)
	}
	profile.Enabled = enabled != 0
	return profile, nil
}
