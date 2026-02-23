package utils

import (
	"fmt"
	"pi/internal/common"
	"regexp"
	"strconv"
	"strings"
)

// ConvertVersionToNumber converts version number to 5-digit number
// Example: 2.5.3 -> 20503
func ConvertVersionToNumber(version string) int {
	result := 0
	parts := strings.Split(version, ".")

	for i, part := range parts {
		if i >= 3 {
			break
		}
		partNum := 0
		for _, char := range part {
			if '0' <= char && char <= '9' {
				partNum = partNum*10 + int(char-'0')
			} else {
				break
			}
		}

		switch i {
		case 0:
			result = partNum * 10000
		case 1:
			result += partNum * 100
		case 2:
			result += partNum
		}
	}

	return result
}

// GetPureVersion gets pure version number based on component type and version
// Example: android-36 -> 36, Build Tools 34.0.0 -> 34.0.0
func GetPureVersion(componentType common.ComponentType, version string) string {
	// Remove spaces from version string
	version = strings.TrimSpace(version)

	// Implement different version extraction logic based on component type
	switch componentType {
	case common.CTBuildTools:
		return extractBuildToolsVersion(version)
	case common.CTPlatforms:
		return extractPlatformVersion(version)
	case common.CTNDK:
		return extractNDKVersion(version)
	case common.CTCMake:
		return extractCMakeVersion(version)
	case common.CTFlutter:
		return extractFlutterVersion(version)
	default:
		// By default, try to extract version number consisting of numbers and dots
		return extractDefaultVersion(version)
	}
}

// extractBuildToolsVersion extracts Build Tools version number
// Example: "Build Tools 34.0.0" -> "34.0.0", "29.0.3" -> "29.0.3"
func extractBuildToolsVersion(version string) string {
	// Remove "Build Tools" prefix
	version = strings.TrimPrefix(version, "Build Tools")
	version = strings.TrimSpace(version)
	return version
}

// extractPlatformVersion extracts Platform version number
// Example: "android-36" -> "36", "android-29" -> "29", "36" -> "36"
func extractPlatformVersion(version string) string {
	// Remove "android-" prefix
	version = strings.TrimPrefix(version, "android-")
	version = strings.TrimSpace(version)
	return version
}

// extractNDKVersion extracts NDK version number
// Example: "25.1.8937393" -> "25.1.8937393", "r21e" -> "r21e"
func extractNDKVersion(version string) string {
	// NDK version number is usually already in pure form, return directly
	return version
}

// extractCMakeVersion extracts CMake version number
// Example: "3.22.1" -> "3.22.1", "cmake-3.10.2" -> "3.10.2"
func extractCMakeVersion(version string) string {
	// Remove "cmake-" prefix (case-insensitive)
	version = strings.ToLower(version)
	version = strings.TrimPrefix(version, "cmake-")
	version = strings.TrimSpace(version)
	return version
}

// extractFlutterVersion extracts Flutter version number
// Example: "3.10.0" -> "3.10.0", "Flutter 3.10.0" -> "3.10.0", "v1.22.6" -> "1.22.6"
func extractFlutterVersion(version string) string {
	// Remove "Flutter" prefix
	version = strings.TrimPrefix(version, "Flutter")
	// Remove "v" prefix
	version = strings.TrimPrefix(version, "v")
	version = strings.TrimSpace(version)
	return version
}

// extractDefaultVersion default version number extraction logic
// Try to extract version number consisting of numbers and dots from string
func extractDefaultVersion(version string) string {
	// Regular expression to match version number format (numbers and dots)
	versionRegex := regexp.MustCompile(`\d+(\.\d+)*`)
	match := versionRegex.FindString(version)
	if match != "" {
		return match
	}
	// If no matching version number found, return original version
	return version
}

// ExtractMajorVersion extracts the major version part (first number) of version number
// Example: "30.0.3" -> "30", "31" -> "31", "Build Tools 29.0.3" -> "29"
func ExtractMajorVersion(version string) int {
	// First get pure version number
	pureVersion := GetPureVersion(common.CTBuildTools, version)

	// Extract major version number (first number part)
	versionParts := strings.Split(pureVersion, ".")
	if len(versionParts) > 0 {
		// Extract pure numbers from version part
		majorPart := versionParts[0]
		majorVersion := ""
		for _, char := range majorPart {
			if char >= '0' && char <= '9' {
				majorVersion += string(char)
			} else {
				break
			}
		}
		if majorVersion != "" {
			if majorNum, err := strconv.Atoi(majorVersion); err == nil {
				return majorNum
			}
		}
	}

	return 0
}

// CompareVersions 比较两个版本号
// v1: 第一个版本号
// v2: 第二个版本号
// 返回值: 1如果v1>v2, -1如果v1<v2, 0如果相等
func CompareVersions(v1, v2 string) int {
	if v1 == "" && v2 == "" {
		return 0
	}
	if v1 == "" {
		return -1
	}
	if v2 == "" {
		return 1
	}

	parts1 := strings.Split(v1, ".")
	parts2 := strings.Split(v2, ".")

	maxLen := len(parts1)
	if len(parts2) > maxLen {
		maxLen = len(parts2)
	}

	for i := 0; i < maxLen; i++ {
		var num1, num2 int

		if i < len(parts1) {
			fmt.Sscanf(parts1[i], "%d", &num1)
		}

		if i < len(parts2) {
			fmt.Sscanf(parts2[i], "%d", &num2)
		}

		if num1 > num2 {
			return 1
		} else if num1 < num2 {
			return -1
		}
	}

	return 0
}
