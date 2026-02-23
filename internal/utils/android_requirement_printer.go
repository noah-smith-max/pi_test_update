package utils

import (
	"pi/internal/common"
	"strings"
)

// PrintRequirements prints Android build tool requirements
// Traverses all requirements, merges versions of the same type and prints after deduplication
// Input: requires - build tool requirement list
// Implementation principle: Uses map[string]struct{} to implement Set functionality, automatically deduplicates
// Output format: Android Build Tools: 30.0.3, 31.0.0
//
//	Android Platform: android-30, android-31
//	Android NDK: 23.1.7779620
//	Android CMake: 3.18.1
//
// Usage: utils.PrintRequirements(requires)
func PrintRequirements(requires []common.OutputAndroidItem) {
	// Collect and merge requirements of the same type
	// Go doesn't have built-in Set type, use map[string]struct{} to implement Set functionality (struct{} doesn't occupy memory, more efficient)
	buildToolsVersions := make(map[string]struct{})
	platformVersions := make(map[string]struct{})
	ndkVersions := make(map[string]struct{})
	cmakeVersions := make(map[string]struct{})

	// Traverse all requirements, collect version information
	for _, req := range requires {
		if req.BuildToolsVersion != "" {
			buildToolsVersions[req.BuildToolsVersion] = struct{}{}
		}
		if req.PlatformVersion != "" {
			platformVersions[req.PlatformVersion] = struct{}{}
		}
		if req.NDKVersion != "" {
			ndkVersions[req.NDKVersion] = struct{}{}
		}
		if req.CMakeVersion != "" {
			cmakeVersions[req.CMakeVersion] = struct{}{}
		}
	}

	// Convert map to comma-separated string
	buildToolsStr := strings.Join(mapKeysToStringSlice(buildToolsVersions), ", ")
	platformStr := strings.Join(mapKeysToStringSlice(platformVersions), ", ")
	ndkStr := strings.Join(mapKeysToStringSlice(ndkVersions), ", ")
	cmakeStr := strings.Join(mapKeysToStringSlice(cmakeVersions), ", ")

	// Directly print all requirements, using left-aligned format, label width unified to 21 characters (width of Android Build Tools)
	PrintInfo("Build Tools", buildToolsStr)
	PrintInfo("Platform", platformStr)
	if ndkStr != "" {
		PrintInfo("NDK", ndkStr)
	}
	if cmakeStr != "" {
		PrintInfo("CMake", cmakeStr)
	}
}

// mapKeysToStringSlice converts map keys to string slice
// Used to convert Set-implemented map to printable string array
// Input: m - map to convert, keys are version strings, values are struct{}
// Return: []string - converted string slice
func mapKeysToStringSlice(m map[string]struct{}) []string {
	result := make([]string, 0, len(m))
	for k := range m {
		result = append(result, k)
	}
	return result
}
