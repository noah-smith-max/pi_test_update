package utils

import (
	"os"
	"path/filepath"

	"pi/internal/common"
)

// ProcessGradleFiles processes gradle configuration files in Android directory
// overwrite: Whether to directly overwrite original files, otherwise generate recommended files
func ProcessGradleFiles(androidDir, compileSdkVersion string, overwrite, needConf bool) {
	// List of files to process
	gradleFiles := []string{
		filepath.Join(androidDir, "build.gradle"),
		filepath.Join(androidDir, "settings.gradle"),
		filepath.Join(androidDir, "build.gradle.kts"),
		filepath.Join(androidDir, "settings.gradle.kts"),
	}

	// Iterate through each file for processing
	for _, filePath := range gradleFiles {
		// Check if file exists
		if _, err := os.Stat(filePath); err == nil {
			common.Log.Infof("Processing Gradle file: %s", filePath)
			// Call ProcessGradleMirror function
			replaceFiles, err := ProcessGradleMirror(filePath, compileSdkVersion, overwrite, needConf)
			if err != nil {
				common.Log.Errorf("Failed to process Gradle file: %v", err)
			} else if len(replaceFiles) > 0 {
				// If replacement file list is returned, add to global variable
				GradleFilesToReplace = append(GradleFilesToReplace, replaceFiles...)
				common.Log.Infof("Gradle recommended file generated: %s", filePath)
			} else if overwrite {
				// In direct overwrite mode, no replacement list returned but file updated
				common.Log.Infof("Gradle file successfully updated: %s", filePath)
			} else {
				common.Log.Infof("Gradle file does not need update: %s", filePath)
			}
		}
	}
}
