package localcli

import (
	"errors"
	"fmt"
	"log/slog"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
)

// Profile describes one locally available CLI runtime.
type Profile struct {
	ID             string
	DisplayName    string
	ProtocolFamily string
	CommandName    string
	PathOverride   string
	FixedArgs      []string
	Enabled        bool
}

// ResolvedRuntime is a validated profile bound to an executable on this host.
type ResolvedRuntime struct {
	Profile    Profile
	Executable string
}

// Registry selects configured local CLI runtimes without owning product state.
type Registry struct {
	profiles map[string]Profile
}

// NewRegistry validates profiles and creates an immutable in-memory registry.
func NewRegistry(profiles []Profile) (*Registry, error) {
	registry := &Registry{profiles: make(map[string]Profile, len(profiles))}
	for _, profile := range profiles {
		profile.ID = strings.TrimSpace(profile.ID)
		profile.DisplayName = strings.TrimSpace(profile.DisplayName)
		profile.ProtocolFamily = strings.TrimSpace(profile.ProtocolFamily)
		profile.CommandName = strings.TrimSpace(profile.CommandName)
		profile.PathOverride = strings.TrimSpace(profile.PathOverride)
		profile.FixedArgs = append([]string(nil), profile.FixedArgs...)

		if err := validateProfile(profile); err != nil {
			return nil, err
		}
		if _, exists := registry.profiles[profile.ID]; exists {
			return nil, fmt.Errorf("duplicate runtime profile %q", profile.ID)
		}
		registry.profiles[profile.ID] = profile
	}
	return registry, nil
}

// Resolve locates the executable selected by a profile.
func (r *Registry) Resolve(id string) (ResolvedRuntime, error) {
	if r == nil {
		return ResolvedRuntime{}, errors.New("runtime registry is not configured")
	}
	profile, ok := r.profiles[id]
	if !ok {
		return ResolvedRuntime{}, fmt.Errorf("runtime profile %q was not found", id)
	}
	if !profile.Enabled {
		return ResolvedRuntime{}, fmt.Errorf("runtime profile %q is disabled", id)
	}
	profile.FixedArgs = append([]string(nil), profile.FixedArgs...)

	executable := profile.PathOverride
	if executable != "" {
		if !filepath.IsAbs(executable) {
			return ResolvedRuntime{}, fmt.Errorf("runtime profile %q path override must be absolute", id)
		}
		info, err := os.Stat(executable)
		if err != nil {
			return ResolvedRuntime{}, fmt.Errorf("inspect runtime profile %q path override: %w", id, err)
		}
		if info.IsDir() {
			return ResolvedRuntime{}, fmt.Errorf("runtime profile %q path override is a directory", id)
		}
		if runtime.GOOS != "windows" && info.Mode().Perm()&0o111 == 0 {
			return ResolvedRuntime{}, fmt.Errorf("runtime profile %q path override is not executable", id)
		}
	} else {
		resolved, err := exec.LookPath(profile.CommandName)
		if err != nil {
			return ResolvedRuntime{}, fmt.Errorf("resolve runtime profile %q command %q: %w", id, profile.CommandName, err)
		}
		executable = resolved
	}

	absolute, err := filepath.Abs(executable)
	if err != nil {
		return ResolvedRuntime{}, fmt.Errorf("resolve runtime profile %q executable: %w", id, err)
	}
	return ResolvedRuntime{Profile: profile, Executable: absolute}, nil
}

// Open creates a local CLI host for a configured runtime.
func (r *Registry) Open(id string, logger *slog.Logger) (*Host, error) {
	runtime, err := r.Resolve(id)
	if err != nil {
		return nil, err
	}
	host, err := New(runtime.Profile.ProtocolFamily, runtime.Executable, logger)
	if err != nil {
		return nil, err
	}
	host.fixedArgs = append([]string(nil), runtime.Profile.FixedArgs...)
	return host, nil
}

func validateProfile(profile Profile) error {
	if profile.ID == "" {
		return errors.New("runtime profile ID is required")
	}
	if profile.DisplayName == "" {
		return fmt.Errorf("runtime profile %q display name is required", profile.ID)
	}
	if profile.ProtocolFamily != "claude" && profile.ProtocolFamily != "codex" {
		return fmt.Errorf("runtime profile %q has unsupported protocol family %q", profile.ID, profile.ProtocolFamily)
	}
	if profile.CommandName == "" {
		return fmt.Errorf("runtime profile %q command name is required", profile.ID)
	}
	return nil
}
