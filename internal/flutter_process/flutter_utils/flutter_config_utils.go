package flutter_utils

import (
	"fmt"
	"os"
	"path/filepath"
	"pi/internal/common"
	"pi/internal/utils"
	"runtime"
)

// UpdateVSCodeSettings updates or creates .vscode/settings.json file in project root directory
// Adds or modifies "flutter.sdk" and "dart.flutterSdkPath" configurations with the provided sdkPath
// Returns false if configuration already exists with the same value
func UpdateVSCodeSettings(rootDir string, sdkPath string) (bool, error) {
	// Define paths for .vscode directory and settings.json file
	settingsFile := utils.GetVSCodeSettingsPath(rootDir)
	// Replace backslashes with forward slashes to avoid JSON escape issues
	normalizedSdkPath := filepath.ToSlash(sdkPath)

	// Prepare key-value pairs to add or modify
	keys := map[string]interface{}{
		common.FlutterSdkKey:         normalizedSdkPath,
		common.DartFlutterSdkPathKey: normalizedSdkPath,
	}

	updated, err := utils.EnsureJSONKeysExists(settingsFile, keys)
	if err != nil {
		return false, err
	}

	// Return false if no changes were made
	if !updated {
		return false, nil
	}

	return true, nil
}

// CreateFlutterCommand creates flutter executable command for user convenience (e.g., flutter pub get)
// Supports Windows and macOS platforms
// Returns: (whether file was modified, error)
func CreateFlutterCommand(projectDir, flutterHome string) (bool, error) {
	if flutterHome == "" {
		return false, fmt.Errorf("flutterHome is empty")
	}

	// Create different command files based on operating system
	if runtime.GOOS == "windows" {
		// Windows platform: create flutter.bat file
		flutterCmdPath := filepath.Join(projectDir, "flutter.bat")
		flutterExePath := filepath.Join(flutterHome, "bin", "flutter.bat")

		// Create flutter.bat file pointing to the actual flutter command
		cmdContent := fmt.Sprintf("@echo off\nREM Flutter command wrapper\nREM This file points to the actual Flutter SDK\n\nif \"%%~1\"==\"\" (\necho Flutter command wrapper\necho This file points to: %s\necho Usage: flutter [command]\nexit /b 1\n)\n\ncall \"%s\" %%*\n", flutterExePath, flutterExePath)

		// Check if file exists and content is the same
		if existingContent, err := os.ReadFile(flutterCmdPath); err == nil {
			if string(existingContent) == cmdContent {
				common.Log.Infof("Flutter executable command already exists with the same content, no modification needed: %s\n", flutterCmdPath)
				return false, nil
			}
		}

		err := os.WriteFile(flutterCmdPath, []byte(cmdContent), 0755)
		if err != nil {
			return false, err
		}

		common.Log.Infof("Added Flutter executable command to project root directory: %s\n", flutterCmdPath)
		common.Log.Infof("This command points to actual Flutter SDK: %s\n", flutterExePath)
	} else if runtime.GOOS == "darwin" {
		// macOS platform: create flutter.sh file
		flutterCmdPath := filepath.Join(projectDir, "flutter.sh")
		flutterExePath := filepath.Join(flutterHome, "bin", "flutter")

		// Create flutter.sh file pointing to the actual flutter command
		cmdContent := fmt.Sprintf("#!/bin/bash\n# Flutter command wrapper\n# This file points to the actual Flutter SDK\n\nif [ $# -eq 0 ]; then\necho 'Flutter command wrapper'\necho 'This file points to: %s'\necho 'Usage: ./flutter.sh [command]'\nexit 1\nfi\n\n\"%s\" \"$@\"\n", flutterExePath, flutterExePath)

		// Check if file exists and content is the same
		if existingContent, err := os.ReadFile(flutterCmdPath); err == nil {
			if string(existingContent) == cmdContent {
				common.Log.Infof("Flutter executable command already exists with the same content, no modification needed: %s\n", flutterCmdPath)
				return false, nil
			}
		}

		err := os.WriteFile(flutterCmdPath, []byte(cmdContent), 0755)
		if err != nil {
			return false, err
		}

		common.Log.Infof("Added Flutter executable command to project root directory: %s\n", flutterCmdPath)
		common.Log.Infof("This command points to actual Flutter SDK: %s\n", flutterExePath)
	}

	return true, nil
}
