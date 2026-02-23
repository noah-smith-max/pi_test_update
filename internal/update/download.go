package update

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

// CheckAndDownload checks and downloads updates
func CheckAndDownload(currentDir string, localVersion, remoteVersion *common.VersionInfo) (string, error) {
	checkList := []string{common.UpdateComponentMain, common.UpdateComponentUpdateInfo}
	var downloadedFile string
	var lastErr error
	hasUpdate := false
	needUpdateVersion := false
	for _, componentType := range checkList {
		if CheckUpdateAvailable(localVersion, remoteVersion, componentType) {
			if !hasUpdate {
				utils.PrintInfoN("Pi update available.")
			}
			hasUpdate = true
			var err error
			downloadedFile, err = DownloadUpdate(currentDir, remoteVersion, componentType)
			if err != nil {
				common.Log.Errorf("DownloadUpdate failed to : %v\n", err)
				lastErr = err
				continue
			}

			switch componentType {
			case common.UpdateComponentMain:
				localVersion.Main.VersionCode = remoteVersion.Main.VersionCode
				localVersion.Main.VersionName = remoteVersion.Main.VersionName
				needUpdateVersion = true
			case common.UpdateComponentUpdateInfo:
				localVersion.UpdateInfo.VersionCode = remoteVersion.UpdateInfo.VersionCode
				localVersion.UpdateInfo.VersionName = remoteVersion.UpdateInfo.VersionName
				needUpdateVersion = true
			}
		}
	}
	if needUpdateVersion {
		if err := updateLocalVersionInfo(currentDir, localVersion); err != nil {
			common.Log.Errorf("failed to update local version info: %v\n", err)
			if lastErr != nil {
				return downloadedFile, fmt.Errorf("failed to update local version info: %w", err)
			}
			return downloadedFile, err
		}
		utils.PrintInfoN("Pi update completed.")
	}
	return downloadedFile, lastErr
}

// CheckUpdateAvailable checks if updates are available
func CheckUpdateAvailable(localVersion, remoteVersion *common.VersionInfo, componentType string) bool {
	common.Log.Infof("Local version: %s (code: %d)\n", localVersion.Main.VersionName, localVersion.Main.VersionCode)
	common.Log.Infof("Remote version: %s (code: %d)\n", remoteVersion.Main.VersionName, remoteVersion.Main.VersionCode)
	switch componentType {
	case common.UpdateComponentMain:
		if localVersion.Main.VersionCode >= remoteVersion.Main.VersionCode {
			common.Log.Infof("main is up to date.")
			return false
		}
	case common.UpdateComponentUpdateInfo:
		if localVersion.UpdateInfo.VersionCode >= remoteVersion.UpdateInfo.VersionCode {
			common.Log.Infof("update_info is up to date.\n")
			return false
		}
	default:
		return false
	}

	return true
}

// getPlatform gets the current platform type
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

func DownloadUpdate(currentDir string, remoteVersion *common.VersionInfo, componentType string) (string, error) {
	platform := getPlatform()
	common.Log.Infof("Current platform: %s\n", platform)

	// Get download URL and default file name
	var downloadURL string
	var downloadInfo common.DownloadInfo
	var defaultFileName string
	var comp common.ComponentVersion
	var desc string
	var downloadFileName string
	isChina := common.CheckIsChina()
	switch componentType {
	case common.UpdateComponentMain:
		comp = remoteVersion.Main
		defaultFileName = "pi_main"
		desc = "Pi main"
	case common.UpdateComponentUpdateInfo:
		comp = remoteVersion.UpdateInfo
		defaultFileName = "pi_update_new"
		desc = "Update tool"
	}
	if !isChina {
		downloadInfo = comp.Download
	} else {
		downloadInfo = comp.DownloadCN
	}
	switch platform {
	case "windows":
		downloadURL = downloadInfo.Windows
		defaultFileName = defaultFileName + ".exe"
		downloadFileName = fmt.Sprintf("%s.zip", componentType)
	case "linux":
		downloadURL = downloadInfo.Linux
		downloadFileName = fmt.Sprintf("%s.tar.gz", componentType)
	case "macos":
		downloadURL = downloadInfo.MacOS
		downloadFileName = fmt.Sprintf("%s.tar.gz", componentType)
	}
	targetFilePath := filepath.Join(currentDir, downloadFileName)
	// Download new version file
	common.Log.Infof("Downloading update from %s\n", downloadURL)
	if err := downloadFile(downloadURL, targetFilePath); err != nil {
		return "", fmt.Errorf("failed to download update: %w", err)
	}

	_, err := utils.UnzipAndEnsureFileName(targetFilePath, currentDir,
		defaultFileName, true)
	if err != nil {
		return "", fmt.Errorf("failed to unzip update: %w", err)
	}
	utils.PrintInstall(desc, comp.VersionName)
	return targetFilePath, nil
}

// downloadFile downloads file to specified path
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

	// Write updated version information back to file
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
