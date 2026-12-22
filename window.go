package main

import (
	"log/slog"
	"sync"
	"time"

	"github.com/wailsapp/wails/v3/pkg/application"
	"github.com/wailsapp/wails/v3/pkg/events"
)

const (
	defaultWindowWidth  = 1180
	defaultWindowHeight = 760
	minWindowWidth      = 900
	minWindowHeight     = 600
)

func newWindowOptions(state WindowState, theme string) application.WebviewWindowOptions {
	options := application.WebviewWindowOptions{
		Name:               "main",
		Title:              appName,
		Width:              defaultWindowWidth,
		Height:             defaultWindowHeight,
		MinWidth:           minWindowWidth,
		MinHeight:          minWindowHeight,
		InitialPosition:    application.WindowCentered,
		BackgroundColour:   windowBackground(theme),
		URL:                "/",
		UseApplicationMenu: true,
		Mac: application.MacWindow{
			TitleBar: application.MacTitleBarDefault,
		},
	}

	if state.Width >= minWindowWidth && state.Height >= minWindowHeight {
		options.Width = state.Width
		options.Height = state.Height
		options.InitialPosition = application.WindowXY
		options.X = state.X
		options.Y = state.Y
	}
	if state.Maximized {
		options.StartState = application.WindowStateMaximised
	}

	return options
}

func windowBackground(theme string) application.RGBA {
	if theme == ThemeLight {
		return application.NewRGB(246, 247, 249)
	}
	return application.NewRGB(15, 17, 23)
}

func focusWindow(window *application.WebviewWindow) {
	if window == nil {
		return
	}
	window.UnMinimise()
	window.Show()
	window.Focus()
}

func trackWindowEvents(window *application.WebviewWindow, tracker *windowStateTracker) {
	if window == nil || tracker == nil {
		return
	}
	watched := []events.WindowEventType{
		events.Common.WindowDidMove,
		events.Common.WindowDidResize,
		events.Common.WindowMaximise,
		events.Common.WindowUnMaximise,
		events.Common.WindowRestore,
	}
	for _, eventType := range watched {
		window.OnWindowEvent(eventType, func(*application.WindowEvent) {
			tracker.schedule(window)
		})
	}
}

type windowStateTracker struct {
	settings *SettingsService
	logger   *slog.Logger

	mu      sync.Mutex
	timer   *time.Timer
	pending *WindowState
}

func newWindowStateTracker(settings *SettingsService, logger *slog.Logger) *windowStateTracker {
	if logger == nil {
		logger = slog.Default()
	}
	return &windowStateTracker{settings: settings, logger: logger}
}

func (t *windowStateTracker) schedule(window *application.WebviewWindow) {
	state := captureWindowState(window)

	t.mu.Lock()
	t.pending = &state
	if t.timer != nil {
		t.timer.Stop()
	}
	t.timer = time.AfterFunc(400*time.Millisecond, t.savePending)
	t.mu.Unlock()
}

func (t *windowStateTracker) savePending() {
	t.mu.Lock()
	defer t.mu.Unlock()

	if t.pending == nil {
		return
	}
	state := *t.pending
	t.pending = nil
	t.timer = nil
	t.saveLocked(state)
}

func (t *windowStateTracker) flush(window *application.WebviewWindow) {
	if window == nil {
		return
	}
	state := captureWindowState(window)

	t.mu.Lock()
	defer t.mu.Unlock()

	if t.timer != nil {
		t.timer.Stop()
		t.timer = nil
	}
	t.pending = nil
	t.saveLocked(state)
}

func (t *windowStateTracker) saveLocked(state WindowState) {
	if err := t.settings.saveWindowState(state); err != nil {
		t.logger.Warn("could not save window state", "error", err)
	}
}

func captureWindowState(window application.Window) WindowState {
	width, height := window.Size()
	x, y := window.Position()
	return WindowState{
		Width:     width,
		Height:    height,
		X:         x,
		Y:         y,
		Maximized: window.IsMaximised(),
	}
}
