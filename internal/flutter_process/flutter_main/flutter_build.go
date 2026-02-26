package flutter_main

import (
	"fmt"
	"path/filepath"
	"pi/internal/android_process/android_utils"
	"pi/internal/common"
	"pi/internal/utils"
)

// BuildFlutterApp builds Flutter application
// projectPath: Root directory of Flutter project
// isAndroid: Whether it's an Android project
// Returns: Build result and possible error
func BuildFlutterApp(projectPath string, isAndroid bool) (string, error) {
	common.Log.Infof("Start building Flutter app: %s\n", projectPath)

	// Execute corresponding build command based on project type
	if isAndroid {
		result, err := runFlutterBuildApk(projectPath)
		if err != nil {
			return "", err
		}
		return result, nil
	}

	// Can extend support for other platform types here
	common.Log.Infof("Android project configuration not detected, cannot determine build target\n")
	return "", nil
}

// runFlutterBuildApk runs flutter build apk command
func runFlutterBuildApk(projectPath string) (string, error) {
	result := ""
	var absPath string
	err := error(nil)
	// Handle case where projectPath is ".", convert to absolute path
	if projectPath == "." {
		absPath, err = filepath.Abs(".")
		if err != nil {
			return "", fmt.Errorf("Failed to get absolute path of current directory: %v", err)
		}
		projectPath = absPath
	}

	// Select flutter command based on operating system type
	flutterCmd := "flutter"
	if utils.GetSystemType() == utils.Windows {
		flutterHome := common.CmdExtra[common.FlutterHomeEnv]
		flutterCmd = filepath.Join(flutterHome, "bin", "flutter.bat")
	}

	// In China with proxy enabled, set git proxy environment variables for current command
	proxyEnv := make(map[string]string)
	if common.CheckIsChina() && common.GlobalProxyInfo.IsActive && common.GlobalProxyInfo.Address != "" {
		common.Log.Infof("Setting git proxy for current command: %s\n", common.GlobalProxyInfo.Address)
		proxyEnv["GIT_HTTP_PROXY"] = common.GlobalProxyInfo.Address
		proxyEnv["GIT_HTTPS_PROXY"] = common.GlobalProxyInfo.Address
		proxyEnv["HTTP_PROXY"] = common.GlobalProxyInfo.Address
		proxyEnv["HTTPS_PROXY"] = common.GlobalProxyInfo.Address
		utils.PrintInfo("Proxy", common.GlobalProxyInfo.Address)
	}

	if common.IsPureFlutter {
		common.Log.Infof("Running flutter pub get to fetch dependencies: %s\n", projectPath)
		result, err = utils.ExecuteCommandWithRealtimeOutputWithEnv(flutterCmd,
			[]string{"pub", "get"}, projectPath, proxyEnv)
		fmt.Printf("\r\x1B[K")
		if err == nil {
			utils.PrintInfo("Flutter pub get", "Success")
		} else {
			fmt.Print(result)
		}
	} else {
		result, err = utils.ExecuteCommandWithRealtimeOutputWithEnv(flutterCmd,
			[]string{"build", "apk", "--debug"}, projectPath, proxyEnv)
		android_utils.HandleBuildResult(result, err, projectPath, common.FlutterAndAndroid)
	}

	// Handle build result

	return result, err
}

func RunVersion(name string) (string, error) {
	// Print version information header
	common.Log.Infof("=== %s Version Output ===\n", name)

	// Use common real-time command execution method
	result, err := utils.ExecuteCommandWithRealtimeOutput(name, []string{"--version"}, ".")

	// Check if command execution was successful
	if err != nil {
		common.Log.Errorf("%s --version execution failed: %v\n", name, err)
		return result, err
	}

	return result, nil
}
