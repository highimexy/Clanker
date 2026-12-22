<p align="center">
  <img src="frontend/public/mascot.png" alt="Clanker mascot" width="180" />
</p>

<h1 align="center">Clanker</h1>

<p align="center">
  A native desktop application built with <a href="https://v3.wails.io/">Wails v3</a>, Go and React + TypeScript (Vite).
</p>

## Stack

- Wails `v3.1.0`
- Go `1.27.5` (go.mod requires Go `1.26+`)
- React 18 + TypeScript + Vite 8
- npm

## Desktop foundation

The project already includes the basics a desktop app needs:

- **Native application menu** — File (Settings `Ctrl/Cmd + ,`, Quit/Close), Edit, View, Window and Help menus.
- **Persistent settings** — theme preference saved as JSON in the user config directory via `SettingsService`.
- **Window state persistence** — window size, position and maximised state are restored on the next launch.
- **Single-instance lock** — launching the app again focuses the existing window instead of opening a second one.
- **File logging** — logs go to stderr and `logs/clanker.log` in the config directory, rotating once at 5 MiB on startup.
- **Typed Go ↔ frontend bindings** — generated TypeScript interfaces and service modules in `frontend/bindings/`.
- **Structured React UI** — sidebar navigation, Overview / Settings / About pages, adaptive light/dark theme, status bar and error handling.
- **Branding** — custom mascot in the UI and generated icons for Windows, macOS and Linux from `build/appicon.png`.

## Development

```sh
wails3 dev
```

This starts the Vite dev server, generates bindings and launches the app with hot reload.

Useful tasks:

```sh
wails3 task build          # production build for the current OS -> bin/
wails3 task run            # build and run
wails3 generate bindings   # regenerate frontend/bindings from Go services
wails3 doctor              # check local toolchain / system dependencies
```

Tests and checks:

```sh
go test ./...              # Go unit tests
cd frontend && npm run build   # TypeScript check + production frontend build
```

## Project structure

```text
.
├── main.go            # Application bootstrap: services, window, menu, lifecycle
├── appservice.go      # AppInfo / OpenConfigDir service exposed to the frontend
├── settings.go        # Persistent settings + window geometry service
├── window.go          # Window options, state tracker and event wiring
├── menu.go            # Native cross-platform application menu
├── logging.go         # stderr + rotating file logger
├── paths.go           # Config directory / settings / log paths
├── settings_test.go   # Settings service tests
├── window_test.go     # Window options tests
├── frontend/
│   ├── src/
│   │   ├── App.tsx              # App shell, data loading, navigation, theme state
│   │   ├── components/          # Sidebar, status bar, icons
│   │   ├── pages/               # Overview, Settings, About
│   │   ├── types.ts             # Shared frontend types and guards
│   │   └── styles.css           # Theme variables and UI styles
│   ├── bindings/                # Generated bindings (do not edit manually)
│   └── public/                  # favicon.png and mascot.png
├── build/             # Platform build assets and Taskfiles (Linux, macOS, Windows, iOS, Android)
├── Taskfile.yml       # Root build/dev tasks
└── build/config.yml   # Product metadata
```

## Data locations

Settings and logs are stored under the OS-specific `os.UserConfigDir()` directory:

- Linux: `~/.config/clanker/settings.json` and `~/.config/clanker/logs/clanker.log`
- macOS/Windows: equivalent user configuration directories

## Linux requirements

Building and running the default Linux backend requires GTK4 and WebKitGTK 6.0 development packages:

```sh
sudo apt update
sudo apt install build-essential pkg-config libgtk-4-dev libwebkitgtk-6.0-dev
```

On Ubuntu 22.04 / Debian 12 (WebKit2GTK 4.1 only) build with the legacy GTK3 stack: `wails3 task build EXTRA_TAGS=gtk3` (requires `libgtk-3-dev libwebkit2gtk-4.1-dev`).
