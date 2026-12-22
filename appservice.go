package main

import (
	"errors"
	"runtime"
	"runtime/debug"
)

// AppInfo describes the running application and environment.
type AppInfo struct {
	Name         string `json:"name"`
	Version      string `json:"version"`
	Description  string `json:"description"`
	Platform     string `json:"platform"`
	Architecture string `json:"architecture"`
	GoVersion    string `json:"goVersion"`
	WailsVersion string `json:"wailsVersion"`
	ConfigDir    string `json:"configDir"`
	LogFile      string `json:"logFile"`
}

// AppService exposes read-only application information to the frontend.
type AppService struct {
	info     AppInfo
	openPath func(string) error
}

func NewAppService(info AppInfo, openPath func(string) error) *AppService {
	return &AppService{info: info, openPath: openPath}
}

// Info returns application metadata and environment details.
func (a *AppService) Info() AppInfo {
	return a.info
}

// OpenConfigDir opens the application's configuration folder in the system file manager.
func (a *AppService) OpenConfigDir() error {
	if a.openPath == nil {
		return errors.New("opening folders is not supported")
	}
	return a.openPath(a.info.ConfigDir)
}

func wailsVersion() string {
	if buildInfo, ok := debug.ReadBuildInfo(); ok {
		for _, dep := range buildInfo.Deps {
			if dep.Path == "github.com/wailsapp/wails/v3" {
				if dep.Replace != nil && dep.Replace.Version != "" {
					return dep.Replace.Version
				}
				if dep.Version != "" {
					return dep.Version
				}
			}
		}
	}
	return "unknown"
}

func currentAppInfo(paths appPaths) AppInfo {
	return AppInfo{
		Name:         appName,
		Version:      appVersion,
		Description:  appDescription,
		Platform:     runtime.GOOS,
		Architecture: runtime.GOARCH,
		GoVersion:    runtime.Version(),
		WailsVersion: wailsVersion(),
		ConfigDir:    paths.ConfigDir,
		LogFile:      paths.LogFile,
	}
}
