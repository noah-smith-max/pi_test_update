package pi_main

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"pi/internal/common"
	"pi/internal/utils"
	"runtime"
)

func checkAndDownload(currentDir string, localVersion, remoteVersion *common.VersionInfo, componentType Proc) (bool, error) {
	needUpdateVersion := false
	checkResult := CheckUpdateAvailable(localVersion, remoteVersion, componentType)
	msg := "update available"
	if checkResult == -1 {
		msg = "download start"
	}
	if checkResult != 0 {
		common.Log.Infof("%s %s.", GetDesc(componentType), msg)
		var err error
		downloadedFile, err := DownloadUpdate(currentDir, remoteVersion, componentType)
		if err != nil {
			return false, err
		}
		// Add executable permission to the downloaded file
		if err := os.Chmod(downloadedFile, 0755); err != nil {
			common.Log.Errorf("Failed to set executable permission for %s: %v\n", downloadedFile, err)
		}

		switch componentType {

		case ProcFlutter:
			localVersion.FlutterInfo.VersionCode = remoteVersion.FlutterInfo.VersionCode
			localVersion.FlutterInfo.VersionName = remoteVersion.FlutterInfo.VersionName
			needUpdateVersion = true
		case ProcAndroid:
			localVersion.AndroidInfo.VersionCode = remoteVersion.AndroidInfo.VersionCode
			localVersion.AndroidInfo.VersionName = remoteVersion.AndroidInfo.VersionName
			needUpdateVersion = true
		case ProcJava:
			localVersion.JavaInfo.VersionCode = remoteVersion.JavaInfo.VersionCode
			localVersion.JavaInfo.VersionName = remoteVersion.JavaInfo.VersionName
			needUpdateVersion = true
		}
	}

	if needUpdateVersion {
		msg = "update"
		if checkResult == -1 {
			msg = "download"
		}
		if err := updateLocalVersionInfo(currentDir, localVersion); err != nil {
			return true, err
		}

	}
	return false, nil
}

// CheckUpdateAvailable checks if updates are available
func CheckUpdateAvailable(localVersion, remoteVersion *common.VersionInfo, componentType Proc) int {
	switch componentType {
	case ProcJava:
		if localVersion.JavaInfo.VersionCode == 0 {
			return -1
		}
		if localVersion.JavaInfo.VersionCode >= remoteVersion.JavaInfo.VersionCode {
			common.Log.Infof("java_info is up to date.")
			return 0
		}
	case ProcAndroid:
		if localVersion.AndroidInfo.VersionCode == 0 {
			return -1
		}
		if localVersion.AndroidInfo.VersionCode >= remoteVersion.AndroidInfo.VersionCode {
			common.Log.Infof("android_info is up to date.")
			return 0
		}
	case ProcFlutter:
		if localVersion.FlutterInfo.VersionCode == 0 {
			return -1
		}
		if localVersion.FlutterInfo.VersionCode >= remoteVersion.FlutterInfo.VersionCode {
			common.Log.Infof("flutter_info is up to date.")
			return 0
		}
	case ProcXcode:
		if localVersion.XcodeInfo.VersionCode == 0 {
			return -1
		}
		if localVersion.XcodeInfo.VersionCode >= remoteVersion.XcodeInfo.VersionCode {
			common.Log.Infof("xcode_info is up to date.")
			return 0
		}
	case ProcNodejs:
		if localVersion.NodejsInfo.VersionCode == 0 {
			return -1
		}
		if localVersion.NodejsInfo.VersionCode >= remoteVersion.NodejsInfo.VersionCode {
			common.Log.Infof("nodejs_info is up to date.")
			return 0
		}
	case ProcGo:
		if localVersion.GoInfo.VersionCode == 0 {
			return -1
		}
		if localVersion.GoInfo.VersionCode >= remoteVersion.GoInfo.VersionCode {
			common.Log.Infof("go_info is up to date.")
			return 0
		}
	}

	return 1
}

// getPlatform gets current platform type
func getPlatform() string {
	switch runtime.GOOS {
	case "windows":
		return "windows"
	case "linux":
		return "linux"
	case "darwin":
		return "macos"
	default:
		return "windows"
	}
}

func DownloadUpdate(currentDir string, remoteVersion *common.VersionInfo, componentType Proc) (string, error) {
	// Get current platform
	platform := getPlatform()
	common.Log.Infof("Current platform: %s\n", platform)

	// Get download URL and default file name
	var downloadURL string
	var defaultFileName string
	var downloadFileName string
	var version common.ComponentVersion
	var downloadInfo common.DownloadInfo
	switch componentType {
	case ProcJava:
		version = remoteVersion.JavaInfo
	case ProcAndroid:
		version = remoteVersion.AndroidInfo
	case ProcFlutter:
		version = remoteVersion.FlutterInfo
	}
	common.Log.Infof("DownloadInfo: %+v\n", version)
	if !common.CheckIsChina() {
		downloadInfo = version.Download
	} else {
		downloadInfo = version.DownloadCN
	}
	switch platform {
	case "windows":
		downloadURL = downloadInfo.Windows
		defaultFileName = fmt.Sprintf("%s.exe", componentType)
		downloadFileName = fmt.Sprintf("%s.zip", componentType)
	case "linux":
		downloadURL = downloadInfo.Linux
		defaultFileName = string(componentType)
		downloadFileName = fmt.Sprintf("%s.tar.gz", componentType)
	case "macos":
		downloadURL = downloadInfo.MacOS
		defaultFileName = string(componentType)
		downloadFileName = fmt.Sprintf("%s.tar.gz", componentType)
	}
	fullFilePath := filepath.Join(currentDir, downloadFileName)
	endFilePath := filepath.Join(currentDir, defaultFileName)
	common.Log.Infof("Downloading update from %s\n", downloadURL)
	// unsupport download by download.StartDownload, need use http.Get
	if err := downloadFile(downloadURL, fullFilePath); err != nil {
		return "", fmt.Errorf("failed to download update: %w", err)
	}
	_, err := utils.UnzipAndEnsureFileName(fullFilePath, currentDir,
		defaultFileName, true)
	if err != nil {
		return "", fmt.Errorf("failed to unzip update: %w", err)
	}
	utils.PrintInstall(GetDesc(componentType), version.VersionName)
	return endFilePath, nil
}

func downloadFile(url, filepath string) error {
	resp, err := http.Get(url)
	if err != nil {
		return fmt.Errorf("failed to download file: %w", err)
	}
	defer resp.Body.Close()

	out, err := os.Create(filepath)
	if err != nil {
		return fmt.Errorf("failed to create file: %w", err)
	}
	defer out.Close()

	_, err = io.Copy(out, resp.Body)
	if err != nil {
		return fmt.Errorf("failed to write file: %w", err)
	}

	return nil
}

// updateLocalVersionInfo updates local version.json file
func updateLocalVersionInfo(currentDir string, localVersion *common.VersionInfo) error {
	localVersionPath := filepath.Join(currentDir, "version.json")

	// Write the updated version information back to the file
	updateJSON, err := json.MarshalIndent(localVersion, "", "  ")
	if err != nil {
		return fmt.Errorf("failed to marshal version info: %w", err)
	}

	if err := os.WriteFile(localVersionPath, updateJSON, 0644); err != nil {
		return fmt.Errorf("failed to write version.json: %w", err)
	}
	common.Log.Infof("Local version.json updated successfully.\n")
	return nil
}
