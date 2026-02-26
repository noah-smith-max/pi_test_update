package flutter_main

import (
	"fmt"
	"path/filepath"
	"pi/internal/common"
	"pi/internal/utils"
	"regexp"
)

func ModifyFlutterSdkVersion(projectPath string, newVersion string) (bool, error) {
	// Build full path to pubspec.yaml file
	pubspecPath := filepath.Join(projectPath, "pubspec.yaml")

	// Check if file exists
	if !utils.FileExists(pubspecPath) {
		return false, fmt.Errorf("pubspec.yaml file does not exist: %s", pubspecPath)
	}

	// Create temporary file, write updated content
	oldVersion := ""
	tempFilePath, err := utils.ProcessFileWithLineHandler(pubspecPath, func(line string) (string, bool, error) {
		// Use regular expression to handle Flutter SDK version update logic
		return handleSdkVersionLine(line, newVersion, &oldVersion)
	})
	if err != nil {
		return false, err
	}

	// Execute file replacement operation
	err = utils.ReplaceFile(pubspecPath, tempFilePath)
	if err != nil {
		return false, err
	}

	return true, nil
}

// handleSdkVersionLine processes a line of text, finds and updates SDK version
// line: current line text
// newVersion: new SDK version
// oldVersion: used to store the found old version
// Returns: processed line, whether updated, possible error
func handleSdkVersionLine(line string, newVersion string, oldVersion *string) (string, bool, error) {
	// Use regular expression to find SDK version
	sdkRegex := regexp.MustCompile(`^(\s*)sdk:\s*["']?(.*?)["']?\s*$`)
	match := sdkRegex.FindStringSubmatch(line)
	if match != nil {
		*oldVersion = match[2]
		// Update version number
		newLine := fmt.Sprintf("%ssdk: '%s'", match[1], newVersion)
		common.Log.Infof("Updated Flutter SDK version from '%s' to '%s'", *oldVersion, newVersion)
		return newLine, true, nil
	}

	return line, false, nil
}
