package main

import (
	"encoding/json"
	"io"
	"log/slog"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"
)

func testLogger() *slog.Logger {
	return slog.New(slog.NewTextHandler(io.Discard, nil))
}

func TestSettingsServiceDefaults(t *testing.T) {
	service := NewSettingsService(filepath.Join(t.TempDir(), "settings.json"), testLogger())

	if got := service.Get().Theme; got != ThemeSystem {
		t.Fatalf("default theme = %q, want %q", got, ThemeSystem)
	}
	if got := service.windowState(); got != (WindowState{}) {
		t.Fatalf("default window state = %+v, want zero value", got)
	}
}

func TestSettingsServiceSetThemePersists(t *testing.T) {
	path := filepath.Join(t.TempDir(), "nested", "settings.json")
	service := NewSettingsService(path, testLogger())

	settings, err := service.SetTheme(" DARK ")
	if err != nil {
		t.Fatalf("SetTheme returned error: %v", err)
	}
	if settings.Theme != ThemeDark {
		t.Fatalf("returned theme = %q, want %q", settings.Theme, ThemeDark)
	}

	reloaded := NewSettingsService(path, testLogger())
	if got := reloaded.Get().Theme; got != ThemeDark {
		t.Fatalf("reloaded theme = %q, want %q", got, ThemeDark)
	}

	info, err := os.Stat(path)
	if err != nil {
		t.Fatalf("stat settings file: %v", err)
	}
	if perm := info.Mode().Perm(); perm != 0o600 {
		t.Fatalf("settings file permissions = %o, want 600", perm)
	}
}

func TestSettingsServiceRejectsInvalidTheme(t *testing.T) {
	path := filepath.Join(t.TempDir(), "settings.json")
	service := NewSettingsService(path, testLogger())

	if _, err := service.SetTheme("neon"); err == nil {
		t.Fatal("SetTheme accepted an invalid theme")
	}
	if got := service.Get().Theme; got != ThemeSystem {
		t.Fatalf("theme changed to %q after invalid update", got)
	}
	if _, err := os.Stat(path); !os.IsNotExist(err) {
		t.Fatalf("settings file was written after invalid update: %v", err)
	}
}

func TestSettingsServiceRecoversFromCorruptFile(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "settings.json")
	if err := os.WriteFile(path, []byte("{not json"), 0o600); err != nil {
		t.Fatalf("write corrupt settings: %v", err)
	}

	service := NewSettingsService(path, testLogger())
	if got := service.Get().Theme; got != ThemeSystem {
		t.Fatalf("theme after corrupt file = %q, want %q", got, ThemeSystem)
	}

	backups, err := filepath.Glob(path + ".corrupt-*")
	if err != nil {
		t.Fatalf("glob backups: %v", err)
	}
	if len(backups) != 1 {
		t.Fatalf("found %d corrupt backups, want 1", len(backups))
	}
}

func TestSettingsServiceWindowStatePersists(t *testing.T) {
	path := filepath.Join(t.TempDir(), "settings.json")
	service := NewSettingsService(path, testLogger())

	want := WindowState{Width: 1280, Height: 800, X: 120, Y: 80, Maximized: true}
	if err := service.saveWindowState(want); err != nil {
		t.Fatalf("saveWindowState returned error: %v", err)
	}

	reloaded := NewSettingsService(path, testLogger())
	if got := reloaded.windowState(); got != want {
		t.Fatalf("reloaded window state = %+v, want %+v", got, want)
	}

	// Saving identical state should not rewrite the file.
	infoBefore, _ := os.Stat(path)
	if err := reloaded.saveWindowState(want); err != nil {
		t.Fatalf("second saveWindowState returned error: %v", err)
	}
	infoAfter, _ := os.Stat(path)
	if !infoAfter.ModTime().Equal(infoBefore.ModTime()) {
		t.Fatal("unchanged window state triggered a rewrite")
	}
}

func TestSettingsServiceSanitizesWindowState(t *testing.T) {
	path := filepath.Join(t.TempDir(), "settings.json")
	service := NewSettingsService(path, testLogger())

	if err := service.saveWindowState(WindowState{Width: 10, Height: 20, X: 50, Y: 60}); err != nil {
		t.Fatalf("saveWindowState returned error: %v", err)
	}
	if got := service.windowState(); got != (WindowState{}) {
		t.Fatalf("sanitized state = %+v, want zero value", got)
	}
}

func TestSettingsServiceReset(t *testing.T) {
	path := filepath.Join(t.TempDir(), "settings.json")
	service := NewSettingsService(path, testLogger())
	if _, err := service.SetTheme(ThemeLight); err != nil {
		t.Fatalf("SetTheme returned error: %v", err)
	}
	if err := service.saveWindowState(WindowState{Width: 1000, Height: 700, X: 10, Y: 20}); err != nil {
		t.Fatalf("saveWindowState returned error: %v", err)
	}

	settings, err := service.Reset()
	if err != nil {
		t.Fatalf("Reset returned error: %v", err)
	}
	if settings.Theme != ThemeSystem {
		t.Fatalf("theme after reset = %q, want %q", settings.Theme, ThemeSystem)
	}
	if got := service.windowState(); got != (WindowState{}) {
		t.Fatalf("window state after reset = %+v, want zero value", got)
	}

	raw, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("read settings file: %v", err)
	}
	var stored storedSettings
	if err := json.Unmarshal(raw, &stored); err != nil {
		t.Fatalf("decode settings file: %v", err)
	}
	if stored.Theme != ThemeSystem || stored.Window != (WindowState{}) {
		t.Fatalf("stored settings after reset = %+v", stored)
	}
}

func TestSettingsServiceConcurrentSetTheme(t *testing.T) {
	path := filepath.Join(t.TempDir(), "settings.json")
	service := NewSettingsService(path, testLogger())
	themes := []string{ThemeLight, ThemeDark, ThemeSystem}

	var wg sync.WaitGroup
	for i := 0; i < 24; i++ {
		wg.Add(1)
		go func(theme string) {
			defer wg.Done()
			if _, err := service.SetTheme(theme); err != nil {
				t.Errorf("SetTheme(%q): %v", theme, err)
			}
		}(themes[i%len(themes)])
	}
	wg.Wait()

	reloaded := NewSettingsService(path, testLogger())
	got := reloaded.Get().Theme
	if !strings.Contains(strings.Join(themes, ","), got) {
		t.Fatalf("persisted theme %q is not a valid theme", got)
	}
}
