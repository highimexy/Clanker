package main

import (
	"embed"
	"fmt"
	"log/slog"
	"os"
	"sync/atomic"

	"github.com/wailsapp/wails/v3/pkg/application"
)

// Wails embeds the compiled frontend from frontend/dist into the Go binary.
//
//go:embed all:frontend/dist
var assets embed.FS

//go:embed build/appicon.png
var appIcon []byte

const (
	appName        = "Clanker"
	appDescription = "Clanker desktop application"
	appIdentifier  = "com.highimexy.clanker"
	appVersion     = "0.1.0"
)

func init() {
	// Registered events generate strongly typed TypeScript definitions.
	application.RegisterEvent[string]("navigate")
}

func main() {
	paths, err := resolveAppPaths()
	if err != nil {
		fmt.Fprintln(os.Stderr, "clanker: cannot resolve application paths:", err)
		os.Exit(1)
	}

	logger, closeLog, logErr := newLogger(paths.LogFile)
	if logErr != nil {
		logger = slog.New(slog.NewTextHandler(os.Stderr, &slog.HandlerOptions{Level: slog.LevelInfo}))
		logger.Warn("file logging disabled", "path", paths.LogFile, "error", logErr)
		closeLog = func() {}
	}
	defer closeLog()

	logger.Info("starting application", "name", appName, "version", appVersion, "platform", currentAppInfo(paths).Platform)

	settings := NewSettingsService(paths.SettingsFile, logger)

	var app *application.App
	appService := NewAppService(currentAppInfo(paths), func(path string) error {
		return app.Browser.OpenFile(path)
	})

	var mainWindowRef atomic.Pointer[application.WebviewWindow]
	getWindow := func() *application.WebviewWindow {
		return mainWindowRef.Load()
	}

	app = application.New(application.Options{
		Name:        appName,
		Description: appDescription,
		Icon:        appIcon,
		Logger:      logger,
		LogLevel:    slog.LevelInfo,
		Services: []application.Service{
			application.NewService(appService),
			application.NewService(settings),
		},
		Assets: application.AssetOptions{
			Handler: application.AssetFileServerFS(assets),
		},
		SingleInstance: &application.SingleInstanceOptions{
			UniqueID: appIdentifier,
			OnSecondInstanceLaunch: func(application.SecondInstanceData) {
				focusWindow(getWindow())
			},
		},
		PanicHandler: func(details *application.PanicDetails) {
			logger.Error("panic recovered", "error", details.Error, "stack", details.StackTrace)
		},
		Mac: application.MacOptions{
			ApplicationShouldTerminateAfterLastWindowClosed: true,
		},
	})

	app.Menu.Set(buildAppMenu(app, getWindow))

	window := app.Window.NewWithOptions(newWindowOptions(settings.windowState(), settings.Get().Theme))
	mainWindowRef.Store(window)

	tracker := newWindowStateTracker(settings, logger)
	trackWindowEvents(window, tracker)
	app.OnShutdown(func() {
		tracker.flush(getWindow())
		logger.Info("application shutting down")
	})

	if err := app.Run(); err != nil {
		logger.Error("application failed", "error", err)
		os.Exit(1)
	}
}
