package main

import (
	"testing"

	"github.com/wailsapp/wails/v3/pkg/application"
)

func TestNewWindowOptionsDefaults(t *testing.T) {
	options := newWindowOptions(WindowState{}, ThemeSystem)

	if options.Title != appName {
		t.Fatalf("title = %q, want %q", options.Title, appName)
	}
	if options.Width != defaultWindowWidth || options.Height != defaultWindowHeight {
		t.Fatalf("size = %dx%d, want %dx%d", options.Width, options.Height, defaultWindowWidth, defaultWindowHeight)
	}
	if options.MinWidth != minWindowWidth || options.MinHeight != minWindowHeight {
		t.Fatalf("min size = %dx%d, want %dx%d", options.MinWidth, options.MinHeight, minWindowWidth, minWindowHeight)
	}
	if options.InitialPosition != application.WindowCentered {
		t.Fatalf("initial position = %v, want centered", options.InitialPosition)
	}
	if !options.UseApplicationMenu {
		t.Fatal("window does not use the application menu")
	}
}

func TestNewWindowOptionsRestoresState(t *testing.T) {
	state := WindowState{Width: 1440, Height: 900, X: 120, Y: 80, Maximized: true}
	options := newWindowOptions(state, ThemeDark)

	if options.Width != state.Width || options.Height != state.Height {
		t.Fatalf("size = %dx%d, want %dx%d", options.Width, options.Height, state.Width, state.Height)
	}
	if options.InitialPosition != application.WindowXY {
		t.Fatalf("initial position = %v, want WindowXY", options.InitialPosition)
	}
	if options.X != state.X || options.Y != state.Y {
		t.Fatalf("position = %d,%d, want %d,%d", options.X, options.Y, state.X, state.Y)
	}
	if options.StartState != application.WindowStateMaximised {
		t.Fatalf("start state = %v, want maximised", options.StartState)
	}
}

func TestNewWindowOptionsIgnoresInvalidSize(t *testing.T) {
	options := newWindowOptions(WindowState{Width: 100, Height: 100, X: 10, Y: 10}, ThemeLight)

	if options.Width != defaultWindowWidth || options.Height != defaultWindowHeight {
		t.Fatalf("size = %dx%d, want default", options.Width, options.Height)
	}
	if options.InitialPosition != application.WindowCentered {
		t.Fatalf("initial position = %v, want centered", options.InitialPosition)
	}
}

func TestWindowBackgroundFollowsTheme(t *testing.T) {
	light := windowBackground(ThemeLight)
	dark := windowBackground(ThemeDark)
	if light == dark {
		t.Fatal("light and dark window backgrounds are identical")
	}
}
