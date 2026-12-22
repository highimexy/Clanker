package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"
)

const (
	ThemeSystem = "system"
	ThemeLight  = "light"
	ThemeDark   = "dark"
)

// Settings is the part of the preferences exposed to the frontend.
type Settings struct {
	Theme string `json:"theme"`
}

// WindowState stores the last known window geometry.
type WindowState struct {
	Width     int  `json:"width"`
	Height    int  `json:"height"`
	X         int  `json:"x"`
	Y         int  `json:"y"`
	Maximized bool `json:"maximized"`
}

type storedSettings struct {
	Theme  string      `json:"theme"`
	Window WindowState `json:"window"`
}

// SettingsService persists user preferences and window geometry to a JSON file.
type SettingsService struct {
	path   string
	logger *slog.Logger

	mu   sync.RWMutex
	data storedSettings
}

func defaultStoredSettings() storedSettings {
	return storedSettings{Theme: ThemeSystem}
}

func NewSettingsService(path string, logger *slog.Logger) *SettingsService {
	if logger == nil {
		logger = slog.Default()
	}
	service := &SettingsService{
		path:   path,
		logger: logger,
		data:   defaultStoredSettings(),
	}
	service.load()
	return service
}

func (s *SettingsService) load() {
	raw, err := os.ReadFile(s.path)
	if err != nil {
		if !errors.Is(err, os.ErrNotExist) {
			s.logger.Warn("could not read settings, using defaults", "path", s.path, "error", err)
		}
		return
	}

	var loaded storedSettings
	if err := json.Unmarshal(raw, &loaded); err != nil {
		backup := fmt.Sprintf("%s.corrupt-%d", s.path, time.Now().Unix())
		if renameErr := os.Rename(s.path, backup); renameErr != nil {
			s.logger.Warn("settings file is corrupt and could not be backed up",
				"path", s.path, "error", err, "backupError", renameErr)
		} else {
			s.logger.Warn("settings file was corrupt; backed it up and restored defaults",
				"path", s.path, "backup", backup, "error", err)
		}
		return
	}

	loaded.Theme = normalizeTheme(loaded.Theme)
	loaded.Window = sanitizeWindowState(loaded.Window)
	s.data = loaded
}

func normalizeTheme(theme string) string {
	switch strings.ToLower(strings.TrimSpace(theme)) {
	case ThemeLight:
		return ThemeLight
	case ThemeDark:
		return ThemeDark
	default:
		return ThemeSystem
	}
}

// Get returns the current user-visible settings.
func (s *SettingsService) Get() Settings {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return Settings{Theme: s.data.Theme}
}

// SetTheme updates and persists the application theme.
func (s *SettingsService) SetTheme(theme string) (Settings, error) {
	normalized := strings.ToLower(strings.TrimSpace(theme))
	if normalized != ThemeSystem && normalized != ThemeLight && normalized != ThemeDark {
		return Settings{}, fmt.Errorf("invalid theme %q: expected %q, %q or %q", theme, ThemeSystem, ThemeLight, ThemeDark)
	}

	s.mu.Lock()
	defer s.mu.Unlock()

	next := s.data
	next.Theme = normalized
	if err := s.saveLocked(next); err != nil {
		return Settings{}, err
	}
	s.data = next
	return Settings{Theme: s.data.Theme}, nil
}

// Reset clears preferences and window geometry back to defaults.
func (s *SettingsService) Reset() (Settings, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	next := defaultStoredSettings()
	if err := s.saveLocked(next); err != nil {
		return Settings{}, err
	}
	s.data = next
	return Settings{Theme: s.data.Theme}, nil
}

// windowState returns the persisted window geometry. It is intentionally
// unexported so Wails does not expose it as a frontend binding.
func (s *SettingsService) windowState() WindowState {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.data.Window
}

// saveWindowState persists window geometry. It is intentionally unexported so
// it is handled only by the native shell.
func (s *SettingsService) saveWindowState(state WindowState) error {
	state = sanitizeWindowState(state)

	s.mu.Lock()
	defer s.mu.Unlock()

	next := s.data
	next.Window = state
	if next == s.data {
		return nil
	}
	if err := s.saveLocked(next); err != nil {
		return err
	}
	s.data = next
	return nil
}

func sanitizeWindowState(state WindowState) WindowState {
	if state.Width < 400 || state.Width > 10000 {
		state.Width = 0
	}
	if state.Height < 300 || state.Height > 10000 {
		state.Height = 0
	}
	if state.Width == 0 || state.Height == 0 {
		state.Width = 0
		state.Height = 0
		state.X = 0
		state.Y = 0
	}
	if state.X < -20000 || state.X > 20000 || state.Y < -20000 || state.Y > 20000 {
		state.X = 0
		state.Y = 0
	}
	return state
}

func (s *SettingsService) saveLocked(data storedSettings) error {
	dir := filepath.Dir(s.path)
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return fmt.Errorf("create settings directory: %w", err)
	}

	payload, err := json.MarshalIndent(data, "", "  ")
	if err != nil {
		return fmt.Errorf("encode settings: %w", err)
	}
	payload = append(payload, '\n')

	tmp, err := os.CreateTemp(dir, ".settings-*.tmp")
	if err != nil {
		return fmt.Errorf("create temporary settings file: %w", err)
	}
	tmpName := tmp.Name()
	cleanup := func() { _ = os.Remove(tmpName) }

	if err := tmp.Chmod(0o600); err != nil {
		_ = tmp.Close()
		cleanup()
		return fmt.Errorf("set settings permissions: %w", err)
	}
	if _, err := tmp.Write(payload); err != nil {
		_ = tmp.Close()
		cleanup()
		return fmt.Errorf("write settings: %w", err)
	}
	if err := tmp.Sync(); err != nil {
		_ = tmp.Close()
		cleanup()
		return fmt.Errorf("sync settings: %w", err)
	}
	if err := tmp.Close(); err != nil {
		cleanup()
		return fmt.Errorf("close settings: %w", err)
	}
	if err := os.Rename(tmpName, s.path); err != nil {
		cleanup()
		return fmt.Errorf("replace settings file: %w", err)
	}
	return nil
}
