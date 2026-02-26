package flutter_utils

import (
	"fmt"
	"os"
	"path/filepath"
	"pi/internal/common"
	"pi/internal/utils"
	"regexp"
	"strings"
)

// CheckFlutterInstallation checks Flutter installation status
func CheckFlutterInstallation(version string) (*common.FlutterInstallationStatus, error) {
	// Get download directory
	downloadPath := utils.GetDownloadDirectory("flutter")

	fvmInstallationPath := ""
	installationPath := ""
	isInstalled := false
	needCheckPath := false
	// 1. Check PATH environment variable
	pathEnv := os.Getenv("PATH")
	// Use filepath.SplitList to handle cross-platform PATH separators
	pathDirs := filepath.SplitList(pathEnv)
	flutterNeedHomeEnv := ""
	for _, dir := range pathDirs {
		// Skip current directory "."
		if dir == "." || dir == "" {
			continue
		}
		// Select flutter.bat (Windows) or flutter (Mac/Linux) based on operating system type
		isInstalled, installationPath = checkInstall(dir, version)
		if isInstalled {
			flutterNeedHomeEnv = filepath.Dir(dir)
			break
		}
	}
	if !isInstalled {
		flutterHomeEnv := os.Getenv("FLUTTER_HOME")
		if flutterHomeEnv != "" {
			homeExePath := filepath.Join(flutterHomeEnv, "bin")
			isInstalled, installationPath = checkInstall(homeExePath, version)
			flutterNeedHomeEnv = flutterHomeEnv
			needCheckPath = true
		}
	}

	// 2. Check default location
	if !isInstalled {
		// Check if installed (default location)
		defalutPath := filepath.Join(downloadPath, version, "bin")
		needCheckPath = true
		flutterNeedHomeEnv = filepath.Join(downloadPath, version)
		isInstalled, installationPath = checkInstall(defalutPath, version)
	}

	// 3. Check FVM location
	if !isInstalled {
		// FVM is usually installed in user directory under .fvm/versions/
		userHome, err := os.UserHomeDir()
		if err == nil {
			fvmInstallationPath = filepath.Join(userHome, ".fvm", "versions", version, "bin")
			flutterNeedHomeEnv = filepath.Join(userHome, ".fvm", "versions", version)
			isInstalled, installationPath = checkInstall(fvmInstallationPath, version)
			needCheckPath = true
		}
	}
	if isInstalled {
		utils.AddFlutterHomeToCmdExtra(flutterNeedHomeEnv)
	}
	return &common.FlutterInstallationStatus{
		Version:          version,
		IsInstalled:      isInstalled,
		InstallationPath: installationPath,
		NeedPath:         needCheckPath,
		DownloadPath:     downloadPath,
	}, nil
}

func checkInstall(dir string, version string) (isInstalled bool, installationPath string) {
	var flutterExe string
	if utils.GetSystemType() == utils.Windows {
		flutterExe = filepath.Join(dir, "flutter.bat")
	} else {
		flutterExe = filepath.Join(dir, "flutter")
	}
	if _, err := os.Stat(flutterExe); err == nil {
		flutterRootDir := filepath.Dir(dir)

		// 1. Check version file in root directory
		versionFilePath := filepath.Join(flutterRootDir, "version")

		// Check if version file exists
		if _, err := os.Stat(versionFilePath); err == nil {
			// Read version file content
			versionContent, err := os.ReadFile(versionFilePath)
			if err == nil {
				// Remove whitespace characters from version number
				versionStr := strings.TrimSpace(string(versionContent))
				// Check if version matches
				if strings.Contains(versionStr, version) {
					isInstalled = true
					installationPath = dir
				}
			}
		} else {
			// 2. If root directory version file doesn't exist, check .dart_tool/version file
			dartToolVersionPath := filepath.Join(flutterRootDir, ".dart_tool", "version")
			if _, err := os.Stat(dartToolVersionPath); err == nil {
				// Read .dart_tool/version file content
				versionContent, err := os.ReadFile(dartToolVersionPath)
				if err == nil {
					// Remove whitespace characters from version number
					versionStr := strings.TrimSpace(string(versionContent))
					// Check if version matches
					if strings.Contains(versionStr, version) {
						isInstalled = true
						installationPath = dir
					}
				}
			}
		}
	}
	return isInstalled, installationPath
}

// ProcessFlutterPackage processes Flutter compressed package
func ProcessFlutterPackage(downloadPath string, fileName string, flutterVersion string) (string, error) {
	zipFilePath := filepath.Join(downloadPath, fileName)
	// Use common unzip method to extract and ensure correct directory name
	common.Log.Infof("Starting to extract Flutter package to: %s\n", downloadPath)
	contentDir, err := utils.UnzipTarAndEnsureDirectoryName(zipFilePath, downloadPath, flutterVersion, true)
	if err != nil {
		return "", fmt.Errorf("Failed to extract Flutter package: %v", err)
	}
	result := filepath.Join(downloadPath, flutterVersion)
	common.Log.Infof("Flutter package processing completed, content directory: %s\n", contentDir)
	return result, nil
}

func CheckFlutterVersion() (bool, error) {
	dir := common.OutputProject.Flutter.Dir
	flutterCmd := "flutter"
	flutterHome := common.CmdExtra[common.FlutterHomeEnv]
	if utils.GetSystemType() == utils.Windows {
		flutterCmd = filepath.Join(flutterHome, "bin", "flutter.bat")
	} else {
		flutterCmd = filepath.Join(flutterHome, "bin", "flutter")
		// Add execution permission to flutter executable for non-Windows systems
		if err := os.Chmod(flutterCmd, 0755); err != nil {
			common.Log.Errorf("Failed to add execution permission to flutter executable: %v\n", err)
		} else {
			common.Log.Infof("Successfully added execution permission to flutter executable: %s\n", flutterCmd)
		}
	}
	proxyEnv := make(map[string]string)
	if common.CheckIsChina() && common.GlobalProxyInfo.IsActive && common.GlobalProxyInfo.Address != "" {
		common.Log.Infof("Setting git proxy for current command: %s\n", common.GlobalProxyInfo.Address)
		proxyEnv["GIT_HTTP_PROXY"] = common.GlobalProxyInfo.Address
		proxyEnv["GIT_HTTPS_PROXY"] = common.GlobalProxyInfo.Address
		proxyEnv["HTTP_PROXY"] = common.GlobalProxyInfo.Address
		proxyEnv["HTTPS_PROXY"] = common.GlobalProxyInfo.Address
	}
	result, err := utils.ExecuteCommandWithRealtimeOutputWithEnv(flutterCmd,
		[]string{"pub", "get"}, dir, proxyEnv)
	fmt.Printf("\r\x1B[K")
	if err == nil {
		utils.PrintInfo("Flutter Version Check", "Success")
	} else {
		if checkFailResult(result) {
			utils.PrintInfo("Flutter Recheck Version", common.OutputProject.Flutter.FlutterVersion)
			return true, nil
		} else {
			fmt.Print(result)
			return false, err
		}
	}
	return false, nil
}

// DependencyConflict represents dependency conflict information
type DependencyConflict struct {
	PackageName    string
	PackageVersion string
	DependencyName string
	DependencyVer  string
}

// checkFailResult checks build failure result, extracts SDK version requirements or dependency conflicts
// Returns whether version requirement was matched, and extracted SDK type and version number
func checkFailResult(result string) bool {
	// Look for "SDK version" pattern
	// Example: "requires SDK version >=2.17.6 <4.0.0"
	if idx := strings.Index(result, "which requires SDK version"); idx != -1 {
		// Extract content after SDK version
		subStr := result[idx+len("which requires SDK version"):]
		subStr = strings.TrimSpace(subStr)

		// Look for version number range, format like: >=2.17.6 <4.0.0
		// Use regular expression to match version number
		// Match version number in >=x.x.x format
		re := regexp.MustCompile(`>=([0-9]+\.[0-9]+\.[0-9]+)`)
		matches := re.FindStringSubmatch(subStr)
		if len(matches) >= 2 {
			version := matches[1]
			common.OutputProject.Flutter.FlutterVersion = GetFlutterVersionByEnv(version)
			return true
		}
	}

	// Look for dependency conflict pattern
	// Example: "flutter_localizations from sdk depends on meta 1.15.0 and anthropic_sdk_dart ^0.2.1 depends on meta ^1.16.0"
	if pkgName, pkgVersion := extractDependencyConflicts(result); pkgName != "" {
		// Find minimum compatible Flutter version based on package version
		resolver := NewFlutterVersionResolver()
		minFlutterVersion := resolver.FindMinimumFlutterVersion(pkgName, pkgVersion)
		if minFlutterVersion != "" {
			common.OutputProject.Flutter.FlutterVersion = minFlutterVersion
			common.Log.Infof("Detected dependency conflict, recommended Flutter version: %s (based on %s %s)",
				minFlutterVersion, pkgName, pkgVersion)
		}
		return true
	}

	return false
}

// extractDependencyConflicts extracts dependency conflict information from build result
// Matches content after "and", returns dependencyName and version (removing ^ symbol)
func extractDependencyConflicts(result string) (string, string) {
	// Match pattern: "... and package version depends on dependency version"
	// Example: "flutter_localizations from sdk depends on meta 1.15.0 and anthropic_sdk_dart ^0.2.1 depends on meta ^1.16.0"
	// Extract dependency and version after "and depends on": meta ^1.16.0
	re := regexp.MustCompile(`from\s+sdk\s+depends\s+on\s+\S+\s+\S+\s+and\s+\S+\s+\S+\s+depends\s+on\s+(\S+)\s+(\S+)`)
	matches := re.FindStringSubmatch(result)

	if len(matches) >= 3 {
		version := strings.TrimPrefix(matches[2], "^")
		version = strings.TrimRight(version, ",")
		return matches[1], version
	}

	return "", ""
}
