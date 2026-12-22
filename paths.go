package main

import (
	"os"
	"path/filepath"
)

// appPaths contains the filesystem locations used by the application.
type appPaths struct {
	ConfigDir    string
	SettingsFile string
	LogFile      string
}

func resolveAppPaths() (appPaths, error) {
	baseDir, err := os.UserConfigDir()
	if err != nil {
		return appPaths{}, err
	}

	configDir := filepath.Join(baseDir, "clanker")
	return appPaths{
		ConfigDir:    configDir,
		SettingsFile: filepath.Join(configDir, "settings.json"),
		LogFile:      filepath.Join(configDir, "logs", "clanker.log"),
	}, nil
}
