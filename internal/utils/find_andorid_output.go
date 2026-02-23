package utils

import (
	"fmt"
	"os"
	"path/filepath"
	"pi/internal/common"
	"runtime"
	"strings"
)

func GetApkFile(projectPath string) []string {
	// Get all module directories from common.OutputProject.Android.Modules
	var allApkPaths []string

	// Check if there is module information
	if len(common.OutputProject.Android.Modules) > 0 {
		// Traverse all modules
		for _, moduleName := range common.OutputProject.Android.Modules {
			// Build the full path to the APK directory
			apkFullDir := getApkOutputDir(projectPath, moduleName)
			// Find APK file
			apkPath := getApkPath(apkFullDir)
			if apkPath != "" {
				allApkPaths = append(allApkPaths, apkPath)
			}
		}
	} else {
		// If no module information, use "app" module by default
		apkFullDir := getApkOutputDir(projectPath, "app")
		apkPath := getApkPath(apkFullDir)
		if apkPath != "" {
			allApkPaths = append(allApkPaths, apkPath)
		}
	}
	return allApkPaths
}

func GetFlutterApkFile(projectPath string) []string {
	var allApkPaths []string

	flutterApkDirs := []string{
		"build/app/outputs/flutter-apk",
	}

	// Traverse all possible APK output directories
	for _, relativeDir := range flutterApkDirs {
		apkFullDir := filepath.Join(projectPath, relativeDir)
		common.Log.Infof("Looking for Flutter APK in directory: %s\n", apkFullDir)

		if _, err := os.Stat(apkFullDir); os.IsNotExist(err) {
			common.Log.Warningf("Flutter APK directory does not exist: %s\n", apkFullDir)
			continue
		}

		// Recursively traverse directory to find APK files
		err := filepath.Walk(apkFullDir, func(path string, info os.FileInfo, err error) error {
			if err != nil {
				return err
			}
			if !info.IsDir() && strings.HasSuffix(strings.ToLower(info.Name()), ".apk") {
				allApkPaths = append(allApkPaths, path)
				common.Log.Infof("Found Flutter APK file: %s\n", path)
			}
			return nil
		})
		if err != nil {
			common.Log.Infof("Error traversing Flutter APK directory: %v\n", err)
		}
	}

	// If no APK files found, log warning
	if len(allApkPaths) == 0 {
		common.Log.Warningf("No Flutter APK files found\n")
	}

	return allApkPaths
}

func getApkOutputDir(projectPath string, moduleName string) string {
	var apkRelativeDir string
	if runtime.GOOS == "windows" {
		apkRelativeDir = fmt.Sprintf("%s\\build\\outputs\\apk\\debug", moduleName)
	} else {
		apkRelativeDir = fmt.Sprintf("%s/build/outputs/apk/debug", moduleName)
	}
	apkFullDir := filepath.Join(projectPath, apkRelativeDir)
	common.Log.Infof("Looking for APK in directory: %s\n", apkFullDir)
	if _, err := os.Stat(apkFullDir); os.IsNotExist(err) {
		if runtime.GOOS == "windows" {
			apkRelativeDir = fmt.Sprintf("%s\\build\\outputs", moduleName)
		} else {
			apkRelativeDir = fmt.Sprintf("%s/build/outputs", moduleName)
		}
	}
	apkFullDir = filepath.Join(projectPath, apkRelativeDir)
	return apkFullDir
}

func getApkPath(apkFullDir string) string {
	var apkPath string
	if _, err := os.Stat(apkFullDir); os.IsNotExist(err) {
		common.Log.Warningf("APK directory does not exist: %s\n", apkFullDir)
	} else {
		// Recursively traverse all directories to find APK files
		err := filepath.Walk(apkFullDir, func(path string, info os.FileInfo, err error) error {
			if err != nil {
				return err
			}
			if !info.IsDir() && strings.HasSuffix(strings.ToLower(info.Name()), ".apk") {
				apkPath = path
				common.Log.Infof("Found APK file: %s\n", apkPath)
				return filepath.SkipDir // Stop traversal after finding
			}
			return nil
		})
		if err != nil {
			common.Log.Infof("Error traversing APK directory: %v\n", err)
		}
	}
	// If no APK file is found, return empty string
	if apkPath == "" {
		common.Log.Warningf("No APK file found\n")
	}
	return apkPath
}

func GetARRFile(projectPath string) string {
	var aarPath string
	// Build full path to aar directory
	var aarRelativeDir string
	if runtime.GOOS == "windows" {
		aarRelativeDir = "build\\outputs\\aar"
	} else {
		aarRelativeDir = "build/outputs/aar"
	}
	aarFullDir := filepath.Join(projectPath, aarRelativeDir)
	if _, err := os.Stat(aarFullDir); os.IsNotExist(err) {
		common.Log.Warningf("aar directory does not exist: %s\n", aarFullDir)
	} else {
		files, err := os.ReadDir(aarFullDir)
		if err != nil {
			common.Log.Infof("Error reading aar directory: %v\n", err)
		} else {
			for _, file := range files {
				if !file.IsDir() && strings.HasSuffix(strings.ToLower(file.Name()), ".aar") {
					aarPath = filepath.Join(aarFullDir, file.Name())
					common.Log.Infof("Found aar file: %s\n", aarPath)
					break
				}
			}
		}
	}
	return aarPath
}
