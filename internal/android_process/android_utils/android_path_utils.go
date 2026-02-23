package android_utils

import (
	"fmt"
	"os"
	"path/filepath"
	"pi/internal/utils"
	"runtime"
)

// GetAndroidSDKPath 获取Android SDK的默认路径
// 根据不同操作系统返回对应的默认路径
func GetAndroidSDKPath() string {
	path := ""
	switch runtime.GOOS {
	case "darwin":
		path = getMacOSAndroidSDKPath()
	case "windows":
		path = getWindowsAndroidSDKPath()
	case "linux":
		path = getLinuxAndroidSDKPath()
	default:
	}
	if path == "" {
		path = utils.GetDownloadDirectory("android-sdk")
	}
	return path
}

// getMacOSAndroidSDKPath 获取macOS上的Android SDK默认路径
func getMacOSAndroidSDKPath() string {
	homeDir, err := os.UserHomeDir()
	if err != nil {
		return ""
	}
	return filepath.Join(homeDir, "Library", "Android", "sdk")
}

// getWindowsAndroidSDKPath 获取Windows上的Android SDK默认路径
func getWindowsAndroidSDKPath() string {
	localAppData := os.Getenv("LOCALAPPDATA")
	if localAppData == "" {
		return ""
	}
	return filepath.Join(localAppData, "Android", "Sdk")
}

// getLinuxAndroidSDKPath 获取Linux上的Android SDK默认路径
func getLinuxAndroidSDKPath() string {
	homeDir, err := os.UserHomeDir()
	if err != nil {
		return ""
	}
	return filepath.Join(homeDir, "Android", "Sdk")
}

// GetAllPossibleAndroidSDKPaths 获取所有可能的Android SDK路径
// 返回一个map，key为操作系统名称，value为对应的路径
func GetAllPossibleAndroidSDKPaths() map[string]string {
	paths := make(map[string]string)

	paths["darwin"] = getMacOSAndroidSDKPath()
	paths["windows"] = getWindowsAndroidSDKPath()
	paths["linux"] = getLinuxAndroidSDKPath()

	return paths
}

// PrintAllPossibleAndroidSDKPaths 打印所有可能的Android SDK路径
func PrintAllPossibleAndroidSDKPaths() {
	paths := GetAllPossibleAndroidSDKPaths()

	for osName, path := range paths {
		if path != "" {
			fmt.Printf("%s: %s\n", osName, path)
		}
	}
}
