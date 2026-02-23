package utils

import (
	"fmt"
	"os"
	"path/filepath"
	"pi/internal/common"
	"strings"
)

// CheckSimilarGradleFile checks if similar Gradle files exist (e.g., gradle-7.5-all and gradle-7.5-bin are considered similar)
func CheckSimilarGradleFile(installPath string) (string, bool) {

	// Check if valid Gradle files exist in the same directory
	downloadDir := filepath.Dir(installPath)
	entries, err := os.ReadDir(downloadDir)
	if err != nil {
		return "", false
	}

	for _, entry := range entries {
		if !entry.IsDir() {
			continue
		}

		entryPath := filepath.Join(downloadDir, entry.Name())
		// Check if the directory is valid
		if exists := CheckGradleInstallationDirectory(entryPath); exists {
			return entryPath, true
		}
	}

	// If not found in the same directory, try converting type and checking parent directory
	downloadDirName := filepath.Base(downloadDir) // Get directory name, e.g., "gradle-7.5-all"

	// Directly replace type in string (all <-> bin)
	var reverseDirName string
	if strings.Contains(downloadDirName, "-bin") {
		reverseDirName = strings.Replace(downloadDirName, "-bin", "-all", 1)
	} else if strings.Contains(downloadDirName, "-all") {
		reverseDirName = strings.Replace(downloadDirName, "-all", "-bin", 1)
	} else {
		// Not a standard Gradle directory name format, cannot convert type
		return "", false
	}

	// Construct directory path for opposite type
	parentDir := filepath.Dir(downloadDir)
	reverseDirPath := filepath.Join(parentDir, reverseDirName)
	secondLevelEntries, err := os.ReadDir(reverseDirPath)
	if err != nil {
		return "", false
	}
	if _, err := os.Stat(reverseDirPath); err == nil {
		// Check if subdirectories of this directory have valid installations
		for _, secondLevelEntry := range secondLevelEntries {
			if secondLevelEntry.IsDir() {
				secondLevelDir := filepath.Join(reverseDirPath, secondLevelEntry.Name())
				if exists := CheckGradleInstallationDirectory(secondLevelDir); exists {
					return secondLevelDir, true
				}
			}
		}
	}

	return "", false
}

// FindGradleExist prepares for Gradle download, checks for similar files and handles folder creation
func FindGradleExist(installPath string) (string, bool, error) {
	// Check if similar Gradle files exist
	if existingPath, exists := CheckSimilarGradleFile(installPath); exists {
		return existingPath, true, nil
	}

	// Create download directory
	downloadDir := filepath.Dir(installPath)
	if err := os.MkdirAll(downloadDir, 0755); err != nil {
		return "", false, fmt.Errorf("failed to create download directory: %w", err)
	}

	return installPath, false, nil
}

// CheckGradleInstallationDirectory checks if Gradle installation directory is valid
func CheckGradleInstallationDirectory(subDir string) bool {
	secondLevelEntries, err := os.ReadDir(subDir)
	if err != nil {
		return false
	}

	for _, secondLevelEntry := range secondLevelEntries {
		if !secondLevelEntry.IsDir() {
			continue
		}

		secondLevelDir := filepath.Join(subDir, secondLevelEntry.Name())
		binDirPath := filepath.Join(secondLevelDir, "bin")
		if isDirectory(binDirPath) {
			gradleBatPath := filepath.Join(binDirPath, "gradle.bat")
			gradleScriptPath := filepath.Join(binDirPath, "gradle")
			if CheckFileExists(gradleBatPath) || CheckFileExists(gradleScriptPath) {
				return true
			}
		}
	}
	return false
}

// isDirectory checks if a path is a directory
func isDirectory(path string) bool {
	info, err := os.Stat(path)
	return err == nil && info.IsDir()
}

// CheckFileExists checks if a file exists
func CheckFileExists(filePath string) bool {
	_, err := os.Stat(filePath)
	return !os.IsNotExist(err)
}

// CreateGradleSymlink creates Gradle symlink
func CreateGradleSymlink(sourcePath, targetPath string) error {
	// Ensure target directory exists
	targetDir := filepath.Dir(targetPath)
	if err := os.MkdirAll(targetDir, 0755); err != nil {
		return fmt.Errorf("failed to create target directory: %w", err)
	}

	// Create symlink using symlink_utils
	return CreateSymlinkForDependencies(sourcePath, targetPath)
}

func CheckAndInstallGradlePath(path string) bool {
	existingPath, exists, _ := FindGradleExist(path)
	if exists {
		common.Log.Infof("Found similar Gradle installation: %s, creating symlink...\n", existingPath)
		// 使用统一的符号链接创建逻辑
		if SetupGradleSymlink(existingPath, path) {
			common.Log.Infof("Gradle symlink created successfully\n")
			CreateGradleLockFiles(path)
			return true
		}
	}
	return false
}

// SetupGradleSymlink sets up Gradle symlink, handles complete logic, returns true only if symlink is created successfully
func SetupGradleSymlink(existingPath, installationPath string) bool {
	// Read contents of existingPath, find first subdirectory
	entries, err := os.ReadDir(existingPath)
	if err != nil {
		return false
	}

	// Find first subdirectory
	var firstSubDir string
	for _, entry := range entries {
		if entry.IsDir() {
			firstSubDir = entry.Name()
			break
		}
	}

	// If no subdirectory found, return failure
	if firstSubDir == "" {
		return false
	}

	// Get full path of firstSubDir
	firstSubDirPath := filepath.Join(existingPath, firstSubDir)

	// Create symlink pointing to the first subdirectory under InstallationPath
	targetSymlinkPath := filepath.Join(installationPath, firstSubDir)

	// Create symlink
	if err := CreateGradleSymlink(firstSubDirPath, targetSymlinkPath); err != nil {
		return false
	}
	return true
}
