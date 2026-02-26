package flutter_main

import (
	"path/filepath"
	"pi/internal/common"
	"pi/internal/flutter_process/flutter_utils"
	"pi/internal/utils"
)

func FlutterConfig(dir string, extraInfo map[string]string) error {
	utils.PrintSubStepInfo("Flutter")
	var err error
	updated := false
	flutterHome := common.CmdExtra[common.FlutterHomeEnv]
	//  d:\piData\flutter\3.0.0
	// Temporarily add flutterHome to Path environment variable, place at the front to increase priority
	common.Log.Infof("flutterHome:%s\n", flutterHome)
	if flutterHome != "" {
		// Use filepath.Join to build path, avoid escape sequence issues
		flutterBinPath := filepath.Join(flutterHome, "bin")
		// Use method from utils package to add path to PATH environment variable
		if err = utils.AddToPathEnvVariable(flutterBinPath); err != nil {
			common.Log.Errorf("Failed to add Flutter SDK path to PATH environment variable: %v\n", err)
		}
	}

	updated, err = flutter_utils.UpdateVSCodeSettings(dir, flutterHome)
	if err != nil {
		return err
	}
	utils.PrintConfig("Flutter Config(VsCode)", updated)

	// if common.CheckIsChina() {
	// 	isMirrorChanged := false

	// 	// Check if PUB_HOSTED_URL environment variable exists
	// 	if os.Getenv("PUB_HOSTED_URL") == "" {
	// 		// Temporarily set environment variable (effective for current process)
	// 		os.Setenv("PUB_HOSTED_URL", "https://pub.flutter-io.cn")
	// 		// Permanently set environment variable (effective after restart)
	// 		utils.AddEnvironmentVariable("PUB_HOSTED_URL", "https://pub.flutter-io.cn")
	// 		isMirrorChanged = true
	// 	}

	// 	// Check if FLUTTER_STORAGE_BASE_URL environment variable exists
	// 	if os.Getenv("FLUTTER_STORAGE_BASE_URL") == "" {
	// 		// Temporarily set environment variable (effective for current process)
	// 		os.Setenv("FLUTTER_STORAGE_BASE_URL", "https://storage.flutter-io.cn")
	// 		// Permanently set environment variable (effective after restart)
	// 		utils.AddEnvironmentVariable("FLUTTER_STORAGE_BASE_URL", "https://storage.flutter-io.cn")
	// 		isMirrorChanged = true
	// 	}
	// 	utils.PrintConfig("Flutter Rep Mirror", isMirrorChanged)
	// }

	// Add flutter executable command to project root directory for user convenience (e.g., flutter pub get)
	if flutterHome != "" {
		if updated, err = flutter_utils.CreateFlutterCommand(dir, flutterHome); err != nil {
			return err
		}
		utils.PrintConfig("Flutter Command", updated)
	}
	return nil
}
