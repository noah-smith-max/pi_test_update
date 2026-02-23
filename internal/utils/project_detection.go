package utils

import (
	"os"
	"path/filepath"
	"pi/internal/common"
)

// BuildType defines build types
const (
	BuildTypeFlutter = "flutter"
	BuildTypeAndroid = "android"
	BuildTypeIOS     = "ios"
	BuildTypeMacOS   = "macos"
	BuildTypeGo      = "go"
	BuildTypeNodeJS  = "nodejs"
	BuildTypeSwift   = "swift"
	Other            = "other"
)

// IsAndroidProject checks if the project is an Android project
// Checks if both build.gradle or build.gradle.kts file and app directory exist
func IsAndroidProject(projectPath string) bool {
	// Android project characteristics: exists build.gradle or build.gradle.kts and app directory
	buildGradlePath := filepath.Join(projectPath, "build.gradle")
	buildGradleKtsPath := filepath.Join(projectPath, "build.gradle.kts")
	settingGradlePath := filepath.Join(projectPath, "settings.gradle")
	settingGradleKtsPath := filepath.Join(projectPath, "settings.gradle.kts")
	appDir := filepath.Join(projectPath, "app")
	gradlewDir := filepath.Join(projectPath, "gradlew.bat")
	// Check if build.gradle or build.gradle.kts file exists
	_, err1 := os.Stat(buildGradlePath)
	_, err2 := os.Stat(buildGradleKtsPath)

	_, err3 := os.Stat(appDir)
	_, err4 := os.Stat(gradlewDir)
	_, err5 := os.Stat(settingGradlePath)
	_, err6 := os.Stat(settingGradleKtsPath)

	settingGradleExists := err5 == nil
	settingGradleKtsExists := err6 == nil

	buildGradleExists := err1 == nil
	buildGradleKtsExists := err2 == nil
	appDirExists := err3 == nil
	gradlewDirExists := err4 == nil

	return (buildGradleExists || buildGradleKtsExists || settingGradleExists ||
		settingGradleKtsExists) && (appDirExists || gradlewDirExists)
}

// IsGoProject checks if the project is a Go project
// Checks if go.mod file exists
func IsGoProject(projectPath string) bool {
	goModPath := filepath.Join(projectPath, "go.mod")
	if _, err := os.Stat(goModPath); err == nil {
		return true
	}
	return false
}

// DetermineBuildType determines build type based on project type list
func DetermineBuildType(projectTypes []common.ProjectType) string {
	for _, projectType := range projectTypes {
		if common.Flutter == projectType {
			return BuildTypeFlutter
		}
	}
	for _, projectType := range projectTypes {
		if common.Android == projectType {
			return BuildTypeAndroid
		}
	}
	// 未明确项目类型，返回Other
	return Other
}
