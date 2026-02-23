package utils

import (
	"pi/internal/common"
	"strconv"
)

// CalculateRecommendedSDKVersion calculates recommended SDK version based on requirement list
// Input: requirements - build tool requirement list
// Return: recommended SDK version string
func CalculateRecommendedSDKVersion(requirements []*common.BuildToolRequirement) string {
	highestVersion := 0

	// Iterate through all requirements to find the highest PlatformVersion
	for _, req := range requirements {
		if req.PlatformVersion != "" {
			// Try to convert version string to integer
			version, err := strconv.Atoi(req.PlatformVersion)
			if err == nil && version > highestVersion {
				highestVersion = version
			}
		}
	}

	// If no version information is found, return default version
	if highestVersion == 0 {
		return "34" // Default to Android 14 (API 34)
	}

	return strconv.Itoa(highestVersion)
}
