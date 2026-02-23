package utils

import (
	"fmt"
)

// GetJavaVersionByAGPVersion gets recommended Java version based on Android Gradle Plugin (AGP) version
// pureVersion: AGP version number (e.g., "8.11.1")
// Returns: Recommended Java version number
func GetJavaVersionByAGPVersion(pureVersion string) string {
	// Use correct version comparison method instead of simple string comparison
	major, minor, _ := parseVersion(pureVersion)
	// Return corresponding Java version based on AGP version
	// Version mapping rules based on Android official documentation: https://developer.android.com/studio/releases/gradle-plugin
	// https://developer.android.com/build/releases/past-releases/agp-7-4-0-release-notes?hl=zh-cn
	// Note: This mapping may need to be adjusted based on official updates
	if pureVersion == "" {
		return "17" // Default to Java 17
	}
	// AGP versions below 4.2
	if major < 4 || (major == 4 && minor < 2) {
		return "8"
	}
	// AGP 4.2.x - 6.x
	if major < 7 {
		return "11"
	}
	// AGP 7.x
	if major < 8 {
		return "11"
	}
	if major < 9 {
		if minor < 10 {
			return "17"
		}
	}
	// AGP 8.2+ (current latest version recommends Java 17)
	return "17"
}

// parseVersion parses version string into major, minor, and patch version numbers
// version: Version string (e.g., "8.11.1", "4.2")
// Returns: Major version, minor version, patch version
func parseVersion(version string) (int, int, int) {
	var major, minor, patch int

	// Use fmt.Sscanf to parse version number
	// Supports "x.y.z" and "x.y" formats
	_, err := fmt.Sscanf(version, "%d.%d.%d", &major, &minor, &patch)
	if err != nil {
		// If parsing three parts fails, try parsing two parts
		_, err := fmt.Sscanf(version, "%d.%d", &major, &minor)
		if err != nil {
			// If parsing two parts also fails, try parsing one part
			_, _ = fmt.Sscanf(version, "%d", &major)
		}
	}

	return major, minor, patch
}
