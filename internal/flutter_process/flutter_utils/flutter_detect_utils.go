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

// ParseVersionConstraint parses version constraint string and extracts version number
// Supports the following formats:
// - ">=3.24.0" -> "3.24.0"
// - ">=3.24.0 <4.0.0" -> "3.24.0"
// - "3.24.0" -> "3.24.0"
// - "^3.24.0" -> "3.24.0"
// - "~3.24.0" -> "3.24.0"
// - ">=3.24.0 <4.0.0" -> "3.24.0"
// - "<4.0.0" -> "4.0.0"
// - "<=4.0.0" -> "4.0.0"
// - ">3.24.0" -> "3.24.0"
// - "^3.24.0 <4.0.0" -> "3.24.0"
// - "~3.24.0 <4.0.0" -> "3.24.0"
// - ">3.24.0 <4.0.0" -> "3.24.0"
// Returns parsed version number, or empty string if parsing fails
func ParseVersionConstraint(version string) string {
	if version == "" {
		return ""
	}

	// Remove leading/trailing whitespace and quotes
	version = strings.TrimSpace(version)
	version = strings.Trim(version, "\"'")

	// Handle caret (^) constraint
	if after, ok := strings.CutPrefix(version, "^"); ok {
		version = after
	}

	// Handle tilde (~) constraint
	if after, ok := strings.CutPrefix(version, "~"); ok {
		version = after
	}

	// Check if there's range constraint (contains space, e.g., "3.24.0 <4.0.0")
	if strings.Contains(version, " ") {
		// Extract first version number
		parts := strings.Fields(version)
		if len(parts) > 0 {
			// First part might be version number or version number with constraint
			firstPart := parts[0]
			// If first part contains operator, extract version number
			if strings.Contains(firstPart, ">=") {
				firstPart = strings.TrimSpace(strings.Split(firstPart, ">=")[1])
			} else if strings.Contains(firstPart, ">") {
				firstPart = strings.TrimSpace(strings.Split(firstPart, ">")[1])
			} else if strings.Contains(firstPart, "<=") {
				firstPart = strings.TrimSpace(strings.Split(firstPart, "<=")[1])
			} else if strings.Contains(firstPart, "<") {
				firstPart = strings.TrimSpace(strings.Split(firstPart, "<")[1])
			}
			version = firstPart
		}
	} else {
		// Handle >= constraint
		if strings.Contains(version, ">=") {
			version = strings.TrimSpace(strings.Split(version, ">=")[1])
		}

		// Handle > constraint (handle after >= to avoid misjudgment)
		if strings.Contains(version, ">") && !strings.Contains(version, ">=") {
			version = strings.TrimSpace(strings.Split(version, ">")[1])
		}

		// Handle <= constraint
		if strings.Contains(version, "<=") {
			version = strings.TrimSpace(strings.Split(version, "<=")[1])
		}

		// Handle < constraint (handle after <= to avoid misjudgment)
		if strings.Contains(version, "<") && !strings.Contains(version, "<=") {
			version = strings.TrimSpace(strings.Split(version, "<")[1])
		}
	}

	// Remove possible quotes
	version = strings.Trim(version, "\"'")

	return version
}

// IsFlutterLibProject detects if a Flutter project is a lib project
// Detection criteria: no android and ios directories
func IsFlutterLibProject(projectPath string) bool {
	// Check if android directory exists
	androidDir := filepath.Join(projectPath, "android")
	if _, err := os.Stat(androidDir); !os.IsNotExist(err) {
		// Android directory exists, not a lib project
		return false
	}

	// Check if ios directory exists
	iosDir := filepath.Join(projectPath, "ios")
	if _, err := os.Stat(iosDir); !os.IsNotExist(err) {
		// iOS directory exists, not a lib project
		return false
	}

	// No android and ios directories, but pubspec.yaml exists, it's a lib project
	return true
}

// IsFlutterProject determines if it's a Flutter project
// Checks if both pubspec.yaml file and lib directory exist
func IsFlutterProject(projectPath string) bool {
	pubspecPath := filepath.Join(projectPath, "pubspec.yaml")
	if _, err := os.Stat(pubspecPath); err == nil {
		libDir := filepath.Join(projectPath, "lib")
		if _, err := os.Stat(libDir); err == nil {
			return true
		}
		packageDir := filepath.Join(projectPath, "packages")
		if _, err := os.Stat(packageDir); err == nil {
			return true
		}
		isMelosProject := IsMelosProject(projectPath)
		if isMelosProject {
			return true
		}
	}
	pubspecPath = filepath.Join(projectPath, "api", "pubspec.yaml")
	if _, err := os.Stat(pubspecPath); err == nil {
		return true
	}

	// Check subfolders for directories containing both pubspec.yaml and lib folder
	entries, err := os.ReadDir(projectPath)
	if err == nil {
		for _, entry := range entries {
			if entry.IsDir() {
				subDirPath := filepath.Join(projectPath, entry.Name())
				// Skip api directory, already checked
				if entry.Name() == "api" {
					continue
				}
				// Check if both pubspec.yaml and lib folder exist in subdirectory
				subPubspecPath := filepath.Join(subDirPath, "pubspec.yaml")
				subLibDir := filepath.Join(subDirPath, "lib")
				if _, err := os.Stat(subPubspecPath); err == nil {
					if _, err := os.Stat(subLibDir); err == nil {
						return true
					}
				}
			}
		}
	}

	return false
}

// DetectDartInfo detects Flutter project
func DetectDartInfo() (common.FlutterInfo, error) {
	info := common.FlutterInfo{
		ProjectPath: common.OutputProject.Flutter.Dir,
	}
	err := error(nil)
	contentStr := ""
	// Main project doesn't need compilation, use subproject dependency versions
	if contentStr, err = getMainInfo(); err != nil {
		return info, err
	}
	info = getDartAndFlutterVersion(contentStr)
	if contentStr2, err2 := getExamInfo(); err2 == nil {
		info2 := getDartAndFlutterVersion(contentStr2)
		if CompareVersions(info2.DartVersion, info.DartVersion) > 0 {
			info.DartVersion = info2.DartVersion
		}
		if CompareVersions(info2.FlutterVersion, info.FlutterVersion) > 0 {
			info.FlutterVersion = info2.FlutterVersion
		}
	}
	if contentStr3, err2 := getLibInfo(); err2 == nil {
		info3 := getDartAndFlutterVersion(contentStr3)
		if CompareVersions(info3.DartVersion, info.DartVersion) > 0 {
			info.DartVersion = info3.DartVersion
		}
		if CompareVersions(info3.FlutterVersion, info.FlutterVersion) > 0 {
			info.FlutterVersion = info3.FlutterVersion
		}
	}

	// Extract flutter_lints and web related dependency versions, and get corresponding dart version
	updateDartVersionFromPackage(contentStr, common.PackageFlutterLints, &info)
	updateDartVersionFromPackage(contentStr, common.PackageWeb, &info)
	updateDartVersionFromPackage(contentStr, common.PackageSharedP, &info)

	return info, nil
}

func getMainInfo() (string, error) {
	pubspecPath := filepath.Join(common.OutputProject.Flutter.Dir, common.FlutterYamlFile)
	if _, err := os.Stat(pubspecPath); os.IsNotExist(err) {
		return "", fmt.Errorf("pubspec.yaml not exist")
	}
	content, err := os.ReadFile(pubspecPath)
	if err != nil {
		return "", err
	}
	return string(content), nil
}

func getExamInfo() (string, error) {
	pubspecPath := filepath.Join(common.OutputProject.Flutter.Dir, "example", common.FlutterYamlFile)
	if _, err := os.Stat(pubspecPath); os.IsNotExist(err) {
		return "", fmt.Errorf("pubspec.yaml not exist")
	}
	content, err := os.ReadFile(pubspecPath)
	if err != nil {
		return "", err
	}
	return string(content), nil
}

func getLibInfo() (string, error) {
	pubspecPath := filepath.Join(filepath.Dir(
		common.OutputProject.Flutter.Dir), common.FlutterYamlFile)
	if _, err := os.Stat(pubspecPath); os.IsNotExist(err) {
		return "", fmt.Errorf("pubspec.yaml not exist")
	}
	content, err := os.ReadFile(pubspecPath)
	if err != nil {
		return "", err
	}
	return string(content), nil
}

func getDartAndFlutterVersion(contentStr string) common.FlutterInfo {
	info := common.FlutterInfo{
		ProjectPath:    common.OutputProject.Flutter.Dir,
		DartVersion:    "",
		FlutterVersion: "",
	}
	if strings.Contains(contentStr, "environment:") {
		lines := strings.Split(contentStr, "\n")
		inEnvironmentBlock := false

		for _, line := range lines {
			trimmedLine := strings.TrimSpace(line)

			// Check if entering environment block
			if trimmedLine == "environment:" {
				inEnvironmentBlock = true
				continue
			}

			// If in environment block, look for sdk line
			if inEnvironmentBlock && strings.HasPrefix(trimmedLine, "sdk:") {
				// Extract sdk version number
				parts := strings.SplitN(trimmedLine, ":", 2)
				if len(parts) >= 2 {
					version := strings.Trim(strings.TrimSpace(parts[1]), "\"'")
					// Remove comment part
					if commentIndex := strings.Index(version, "#"); commentIndex != -1 {
						version = strings.TrimSpace(version[:commentIndex])
					}
					version = strings.TrimSpace(version)
					if version != "" {
						// Handle version number, get minimum and maximum version numbers
						minVersion := processVersionConstraint(version)
						// Keep original version information for display
						info.DartVersion = minVersion
					}
				}
			}

			// If in environment block, look for flutter line
			//   flutter: 3.41.2 # update `.fvmrc` config
			if inEnvironmentBlock && strings.HasPrefix(trimmedLine, "flutter:") {
				// Extract flutter version number
				parts := strings.SplitN(trimmedLine, ":", 2)
				if len(parts) >= 2 {
					// Remove leading/trailing whitespace and quotes
					versionPart := strings.Trim(strings.TrimSpace(parts[1]), "\"'")
					// Remove part after space (including comment)
					if spaceIndex := strings.Index(versionPart, " "); spaceIndex != -1 {
						versionPart = versionPart[:spaceIndex]
					}
					// Remove comment part
					if commentIndex := strings.Index(versionPart, "#"); commentIndex != -1 {
						versionPart = versionPart[:commentIndex]
					}
					// Remove leading/trailing whitespace again to ensure clean version number
					versionPart = strings.TrimSpace(versionPart)
					if versionPart != "" {
						// Handle version number, get minimum and maximum version numbers
						minVersion := processVersionConstraint(versionPart)
						// Keep original version information for display
						info.FlutterVersion = minVersion
					}
				}
			}

			// If encountering non-indented line, consider environment block ended
			if inEnvironmentBlock && trimmedLine != "" && !strings.HasPrefix(line, " ") && !strings.HasPrefix(line, "\t") {
				break
			}
		}
	}
	return info
}

// getDartVersionFromPackage gets corresponding dart version based on package name and version
func getDartVersionFromPackage(packageName, packageVersion string) string {
	// Convert version number to 5-digit number
	versionNum := utils.ConvertVersionToNumber(packageVersion)
	// Return corresponding dart version based on package name and version
	switch packageName {
	case common.PackageFlutterLints:
		// flutter_lints package version mapping
		// Reference: https://github.com/flutter/packages/blob/main/packages/flutter_lints/CHANGELOG.md
		if versionNum >= 10000 && versionNum < 20000 {
			return "2.17.0"
		}
		if versionNum >= 20000 && versionNum < 30000 {
			return "2.17.0"
		}
		if versionNum >= 30000 && versionNum < 40000 {
			return "3.0.0"
		}
		if versionNum >= 40000 && versionNum < 50000 {
			return "3.3.0"
		}
		if versionNum >= 50000 && versionNum < 60000 {
			return "3.5.0"
		}
		if versionNum >= 60000 {
			return "3.8.0"
		}
		return ""
	case common.PackageWeb:
		// web package version mapping
		// Reference: https://pub.dev/packages/web/versions
		if versionNum >= 10000 {
			return "3.4.0"
		}
		if versionNum >= 0 {
			return "3.2.0"
		}
		return ""
	case common.PackageSharedP:
		// shared_preferences package version mapping
		// Reference: https://pub.dev/packages/shared_preferences/versions
		return GetSharedPV(versionNum)
	default:
		return ""
	}
}

func GetSharedPV(versionNum int) string {
	// 2.5.43 -> 3.9
	if versionNum >= 20504 {
		return "3.9.0"
	}
	// 2.3.5-2.3.4 -> 3.5
	if versionNum >= 20304 && versionNum < 20504 {
		return "3.5.0"
	}
	// 2.3.3-2.3.2 -> 3.4
	if versionNum >= 20302 && versionNum < 20304 {
		return "3.4.0"
	}
	// 2.3.1-2.3.0 -> 3.3
	if versionNum >= 20300 && versionNum < 20302 {
		return "3.3.0"
	}
	// 2.2.3 -> 3.1
	if versionNum == 20203 {
		return "3.1.0"
	}
	// 2.2.2-2.2.1 -> 2.19
	if versionNum >= 20201 && versionNum < 20203 {
		return "2.19.0"
	}
	// 2.2.0-2.1.2 -> 2.18
	if versionNum >= 20102 && versionNum <= 20200 {
		return "2.18.0"
	}
	// 2.1.1-2.0.20 -> 2.17
	if versionNum >= 20020 && versionNum <= 20101 {
		return "2.17.0"
	}
	// 2.0.18-2.0.7 -> 2.14
	if versionNum >= 20007 && versionNum <= 20018 {
		return "2.14.0"
	}
	// 2.0.6-2.0.0 -> 2.12
	if versionNum >= 20000 && versionNum <= 20006 {
		return "2.12.0"
	}
	// 0.5.x -> 2.1
	if versionNum >= 500 && versionNum < 600 {
		return "2.1.0"
	}
	// 0.4.x -> 2.0
	if versionNum >= 400 && versionNum < 500 {
		return "2.0.0"
	}
	// 0.3.x-0.1.x -> 1.8
	if versionNum >= 100 && versionNum < 400 {
		return "1.8.0"
	}
	return ""
}

// extractDartVersionFromPackage extracts specified package version from pubspec.yaml and returns corresponding dart version
func extractDartVersionFromPackage(contentStr, packageName string) string {
	lines := strings.Split(contentStr, "\n")
	inDependenciesBlock := false
	inDevDependenciesBlock := false

	for _, line := range lines {
		trimmedLine := strings.TrimSpace(line)

		// Check if entering dependencies block
		if trimmedLine == "dependencies:" {
			inDependenciesBlock = true
			inDevDependenciesBlock = false
			continue
		}

		// Check if entering dev_dependencies block
		if trimmedLine == "dev_dependencies:" {
			inDevDependenciesBlock = true
			inDependenciesBlock = false
			continue
		}

		// Check if specified package exists
		if inDependenciesBlock || inDevDependenciesBlock {
			if strings.HasPrefix(trimmedLine, packageName+":") {
				// Extract package version number
				parts := strings.SplitN(trimmedLine, ":", 2)
				if len(parts) >= 2 {
					version := strings.Trim(strings.TrimSpace(parts[1]), "\"'")
					if version != "" {
						// Remove ^ prefix
						version = strings.TrimPrefix(version, "^")
						// Get corresponding dart version
						return getDartVersionFromPackage(packageName, version)
					}
				}
			}
		}

		// If encountering non-indented line, consider block ended
		if (inDependenciesBlock || inDevDependenciesBlock) && trimmedLine != "" && !strings.HasPrefix(line, " ") && !strings.HasPrefix(line, "\t") {
			break
		}
	}

	return ""
}

// updateDartVersionFromPackage extracts specified package version from pubspec.yaml and updates DartInfo
func updateDartVersionFromPackage(contentStr, packageName string, info *common.FlutterInfo) {
	dartVersion := extractDartVersionFromPackage(contentStr, packageName)
	if dartVersion != "" {
		// Compare with original dart version, take the larger value
		if CompareVersions(dartVersion, info.DartVersion) > 0 {
			// Update dart version display
			info.DartVersion = dartVersion
		}
	}
}

func CompareVersions(v1, v2 string) int {
	v1Num := utils.ConvertVersionToNumber(v1)
	v2Num := utils.ConvertVersionToNumber(v2)
	if v1Num > v2Num {
		return 1
	} else if v1Num < v2Num {
		return -1
	}
	return 0
}

// processVersionConstraint processes version constraint
// For fixed version numbers (e.g., "3.3.4"), returns minimum version 3.3.4
// For range version numbers (e.g., ">=3.3.4 <4.0.0"), parses and returns minimum version
// For caret-prefixed version numbers (e.g., "^3.10.0"), equivalent to ">=3.10.0 <4.0.0"
func processVersionConstraint(version string) (minVersion string) {
	// Default value
	minVersion = ""

	// Check if it's already a range version
	if strings.Contains(version, ">=") && strings.Contains(version, "<") {
		// Handle range version like ">=3.3.4 <4.0.0"
		parts := strings.Fields(version)
		if len(parts) >= 2 {
			if strings.HasPrefix(parts[0], ">=") {
				minVersion = strings.TrimPrefix(parts[0], ">=")
			}
		}
	} else if strings.HasPrefix(version, ">=") {
		// Only minimum version
		minVersion = strings.TrimPrefix(version, ">=")
	} else if strings.HasPrefix(version, "^") {
		// Handle caret-prefixed version like ^3.10.0
		// Remove caret prefix
		minVersion = strings.TrimPrefix(version, "^")
	} else {
		// Handle fixed version
		minVersion = version
	}

	return minVersion
}

// ExtractFlutterVersionFromLock extracts Flutter version from pubspec.lock file
// Returns Flutter version string, or empty string if extraction fails
func ExtractFlutterVersionFromLock(projectPath string) string {
	pubspecLockPath := filepath.Join(projectPath, "pubspec.lock")
	if _, err := os.Stat(pubspecLockPath); os.IsNotExist(err) {
		return ""
	}

	content, err := os.ReadFile(pubspecLockPath)
	if err != nil {
		return ""
	}

	lines := strings.Split(string(content), "\n")
	inSdksSection := false
	var flutterVersion string
	var dartVersion string

	for _, line := range lines {
		trimmedLine := strings.TrimSpace(line)

		// Check if entering sdks block
		if trimmedLine == "sdks:" {
			inSdksSection = true
			continue
		}

		// If in sdks block, look for flutter line
		if inSdksSection && strings.HasPrefix(trimmedLine, "flutter:") {
			// Extract flutter version number
			parts := strings.SplitN(trimmedLine, ":", 2)
			if len(parts) >= 2 {
				version := strings.Trim(strings.TrimSpace(parts[1]), "\"'")
				if version != "" {
					flutterVersion = ParseVersionConstraint(version)
				}
			}
		}

		// If in sdks block, look for dart line
		if inSdksSection && strings.HasPrefix(trimmedLine, "dart:") {
			// Extract dart version number
			parts := strings.SplitN(trimmedLine, ":", 2)
			if len(parts) >= 2 {
				version := strings.Trim(strings.TrimSpace(parts[1]), "\"'")
				if version != "" {
					dartVersion = ParseVersionConstraint(version)
				}
			}
		}

		// If encountering non-indented line, consider sdks block ended
		if inSdksSection && trimmedLine != "" && !strings.HasPrefix(line, " ") && !strings.HasPrefix(line, "\t") {
			break
		}
	}

	// Simplify version representation, only keep main Flutter version part
	// Example: 3.18.0-18.0.pre.54 -> 3.18.0
	if flutterVersion != "" {
		if idx := strings.Index(flutterVersion, "-"); idx != -1 {
			flutterVersion = flutterVersion[:idx]
		}
	}
	// If no Flutter version but has Dart version, infer Flutter version from Dart version
	if dartVersion != "" {
		dartVersionNum := ConvertStringVersionToNumber(dartVersion)
		flutterVersionNum := GetFlutterVersionsByDartNumber(dartVersionNum)
		if flutterVersion != "" && ConvertStringVersionToNumber(flutterVersion) <
			flutterVersionNum {
			flutterVersion = NumToVersionString(flutterVersionNum)
		}
	}

	return flutterVersion
}

// ExtractGradleVersion extracts Gradle version from android directory of Flutter project
// Returns Gradle version string, or empty string if extraction fails
func ExtractGradleVersion(androidDir string) string {
	propertiesPath := filepath.Join(androidDir, "gradle", "wrapper", "gradle-wrapper.properties")

	if _, err := os.Stat(propertiesPath); os.IsNotExist(err) {
		return ""
	}

	content, err := os.ReadFile(propertiesPath)
	if err != nil {
		return ""
	}

	re := regexp.MustCompile(`gradle-([0-9.]+)-all\.zip`)
	matches := re.FindStringSubmatch(string(content))
	if len(matches) > 1 {
		return matches[1]
	}

	return ""
}
