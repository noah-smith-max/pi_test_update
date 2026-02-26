package flutter_main

import (
	"fmt"
	"os"
	"path/filepath"
	"pi/internal/common"
	"pi/internal/flutter_process/flutter_utils"
	"pi/internal/utils"
	"runtime"
)

var tryTime int = 0

// var flutterDectectResult common.FlutterDectectResult

// FlutterProcess handles Flutter projects
func FlutterProcess(rootDir string) (result *common.ProcessResult, err error) {
	flutterVersion := common.OutputProject.Flutter.FlutterVersion
	result = &common.ProcessResult{
		Paths:     []string{},
		ExtraInfo: make(map[string]string),
	}
	if utils.GetConfig().TestMode {
		if flutterVersion != "" {
			if err = utils.SetupTestModeSymlinks(
				fmt.Sprintf("flutter\\%s", flutterVersion)); err != nil {
				common.Log.Errorf("Failed to set up symlink: %v\n", err)
			}
		}
		if utils.GetConfig().TestModeConfig.TestStep == 0 {
			return result, nil
		}
	}
	// Check installation status
	common.Log.Infof("[Checking Flutter installation status]\n")
	common.Log.Infof("Checking installation status for Flutter version %s...\n", flutterVersion)

	statusResult, err := flutter_utils.CheckFlutterInstallation(flutterVersion)
	if err != nil {
		common.Log.Debugf("Error checking Flutter: %v\n", err)
	}
	if statusResult.IsInstalled {
		result.Paths = append(result.Paths, statusResult.InstallationPath)
	}
	// Save check result
	checkFile, err := utils.SaveToJSONFile(statusResult, utils.LogTypeFlutterInstallCheck)
	if err != nil {
		common.Log.Debugf("Failed to save Flutter installation check result: %v\n", err)
	} else {
		common.Log.Infof("Flutter installation check result saved to: %s\n", checkFile)
	}

	if !statusResult.IsInstalled {
		common.Log.Infof("[Executing Flutter download]\n")
		common.Log.Infof("Starting to prepare download for Flutter version %s...\n", flutterVersion)

		// Set different Flutter download URL and filename based on operating system type
		var platform, archSuffix string
		switch runtime.GOOS {
		case "darwin": // macOS
			platform = "macos"
			// Detect macOS architecture
			if runtime.GOARCH == "arm64" && utils.ConvertVersionToNumber(flutterVersion) >= 30000 {
				archSuffix = "_arm64"
				common.Log.Infof("Detected macOS arm64 architecture, will download arm64 version of Flutter SDK\n")
			} else {
				archSuffix = ""
				common.Log.Infof("Detected macOS intel architecture, will download intel version of Flutter SDK\n")
			}
		case "windows": // Windows
			platform = "windows"
			archSuffix = ""
		default:
			common.Log.Errorf("Unsupported operating system: %s\n", runtime.GOOS)
			return result, fmt.Errorf("Unsupported operating system: %s", runtime.GOOS)
		}

		// Build download URL, add different suffix based on architecture
		downloadUrls := []string{fmt.Sprintf(
			"https://storage.googleapis.com/flutter_infra_release/releases/stable/%s/flutter_%s%s_%s-stable.zip",
			platform, platform, archSuffix, flutterVersion)}
		if common.CheckIsChina() && utils.ConvertVersionToNumber(flutterVersion) <= 34101 {
			chinaDownloadUrl := []string{fmt.Sprintf(
				"https://storage.flutter-io.cn/flutter_infra_release/releases/stable/%s/flutter_%s%s_%s-stable.zip",
				platform, platform, archSuffix, flutterVersion)}
			downloadUrls = append(chinaDownloadUrl, downloadUrls...)
		}

		downloadTask := &common.DownloadTask{
			FileName:      fmt.Sprintf("flutter_%s%s_%s-stable.zip", platform, archSuffix, flutterVersion),
			DownloadPath:  statusResult.DownloadPath,
			DownloadUrls:  downloadUrls,
			ComponentName: "Flutter",
			Version:       flutterVersion,
		}

		// Save download task
		taskFilePath, err := utils.SaveToJSONFile(downloadTask, utils.LogTypeDownloadPrepare)
		if err != nil {
			common.Log.Errorf("Failed to save Flutter download task: %v\n", err)
		} else {
			common.Log.Infof("Flutter download task saved to: %s\n", taskFilePath)
			common.Log.Infof("Preparing to download: %s\n", downloadTask.FileName)
			common.Log.Infof("Target path: %s\n", downloadTask.DownloadPath)
			common.Log.Infof("Number of available download sources: %d\n", len(downloadUrls))

			// Start downloading
			err := utils.StartDownload(downloadTask)
			if err != nil {
				common.Log.Errorf("Flutter download failed: %v\n", err)
				return result, err
			} else {
				common.Log.Infof("Flutter download successful\n")
				flutterPath, err := flutter_utils.ProcessFlutterPackage(downloadTask.DownloadPath,
					downloadTask.FileName, flutterVersion)
				if err != nil {
					common.Log.Errorf("Failed to process Flutter download file: %v\n", err)
					return result, err
				} else {
					utils.AddFlutterHomeToCmdExtra(flutterPath)
					result.Paths = append(result.Paths, flutterPath)
					common.Log.Infof("Flutter download file processed successfully: %+v\n", flutterPath)
					utils.PrintInstall("Flutter", flutterVersion)

					// On macOS, add execution permission to Flutter executable
					if runtime.GOOS == "darwin" {
						flutterBinPath := filepath.Join(flutterPath, "bin", "flutter")
						if err := os.Chmod(flutterBinPath, 0755); err != nil {
							common.Log.Errorf("Failed to add execution permission to Flutter executable: %v\n", err)
						} else {
							common.Log.Infof("Successfully added execution permission to Flutter executable: %s\n", flutterBinPath)
						}
					}
				}
			}
		}
	} else {
		utils.PrintInstall("Flutter", flutterVersion)
	}
	if common.OutputProject.Flutter.NeedCheck && tryTime < 5 {
		tryTime++
		needUpdate, err := flutter_utils.CheckFlutterVersion()
		if err != nil {
			return result, err
		}
		if needUpdate {
			return FlutterProcess(rootDir)
		} else {
			// check success
			compileSdk, ndkVersion := GetCompileSdkAndNdkByFlutterVersion(
				flutter_utils.ConvertStringVersionToNumber(
					common.OutputProject.Flutter.FlutterVersion))
			common.ExtraInfo[string(common.CompileSdk)] = compileSdk
			common.ExtraInfo[string(common.NDKVersion)] = ndkVersion
		}
	}
	return result, nil
}
