package android_main

import (
	"pi/internal/android_process/android_utils"
	"pi/internal/common"
	"pi/internal/utils"
	"runtime"
)

// BuildAndroidApp builds Android app
// projectPath: Root directory of Android project
// Returns: Build result and possible error
func BuildAndroidApp(projectPath string) (string, error) {
	common.Log.Infof("Starting to build Android app: %s\n", projectPath)
	// Select correct gradlew command based on platform
	var gradlewCmd string
	if runtime.GOOS == "windows" {
		gradlewCmd = ".\\gradlew.bat"
	} else {
		gradlewCmd = "./gradlew"
	}
	result, err := utils.ExecuteCommandWithRealtimeOutput(gradlewCmd,
		[]string{"assembleDebug", "--console=rich"}, projectPath)

	// Handle构建结果
	android_utils.HandleBuildResult(result, err, projectPath, common.Normal)

	return result, nil
}
