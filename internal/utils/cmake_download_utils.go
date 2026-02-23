package utils

import (
	"fmt"
	"pi/internal/common"
)

// Platform index constants
const (
	IndexLinux   = 0
	IndexMac     = 1
	IndexWindows = 2
)

// CMakeDownloadMap stores mapping from version to platform array
// Platform array length is 3, order: [linux, mac, windows]
type CMakeDownloadMap map[string][3]string

// Global CMake download information mapping - static storage
var cmakeDownloads CMakeDownloadMap = map[string][3]string{
	"4.1.2": {
		"cmake-4.1.2-linux.zip",
		"cmake-4.1.2-darwin.zip",
		"cmake-4.1.2-windows.zip",
	},
	"4.1.1": {
		"cmake-4.1.1-linux.zip",
		"cmake-4.1.1-darwin.zip",
		"cmake-4.1.1-windows.zip",
	},
	"4.1.0": {
		"cmake-4.1.0-linux.zip",
		"cmake-4.1.0-darwin.zip",
		"cmake-4.1.0-windows.zip",
	},
	"4.0.3": {
		"cmake-4.0.3-linux.zip",
		"cmake-4.0.3-darwin.zip",
		"cmake-4.0.3-windows.zip",
	},
	"4.0.2": {
		"cmake-4.0.2-linux.zip",
		"cmake-4.0.2-darwin.zip",
		"cmake-4.0.2-windows.zip",
	},
	"3.31.6": {
		"cmake-3.31.6-linux.zip",
		"cmake-3.31.6-darwin.zip",
		"cmake-3.31.6-windows.zip",
	},
	"3.31.5": {
		"cmake-3.31.5-linux.zip",
		"cmake-3.31.5-darwin.zip",
		"cmake-3.31.5-windows.zip",
	},
	"3.31.4": {
		"cmake-3.31.4-linux.zip",
		"cmake-3.31.4-darwin.zip",
		"cmake-3.31.4-windows.zip",
	},
	"3.31.1": {
		"cmake-3.31.1-linux.zip",
		"cmake-3.31.1-darwin.zip",
		"cmake-3.31.1-windows.zip",
	},
	"3.31.0": {
		"cmake-3.31.0-linux.zip",
		"cmake-3.31.0-darwin.zip",
		"cmake-3.31.0-windows.zip",
	},
	"3.30.5": {
		"cmake-3.30.5-linux.zip",
		"cmake-3.30.5-darwin.zip",
		"cmake-3.30.5-windows.zip",
	},
	"3.30.4": {
		"cmake-3.30.4-linux.zip",
		"cmake-3.30.4-darwin.zip",
		"cmake-3.30.4-windows.zip",
	},
	"3.30.3": {
		"cmake-3.30.3-linux.zip",
		"cmake-3.30.3-darwin.zip",
		"cmake-3.30.3-windows.zip",
	},
	"3.22.1": {
		"cmake-3.22.1-linux.zip",
		"cmake-3.22.1-darwin.zip",
		"cmake-3.22.1-windows.zip",
	},
	"3.18.1": {
		"cmake-3.18.1-linux.zip",
		"ba34c321f92f6e6fd696c8354c262c122f56abf8.cmake-3.18.1-darwin.zip",
		"7c386a739f915f5bd60051f2572c24782388e807.cmake-3.18.1-windows.zip",
	},
	"3.10.2": {
		"cmake-3.10.2-linux-x86_64.zip",
		"cmake-3.10.2-darwin-x86_64.zip",
		"cmake-3.10.2-windows-x86_64.zip",
	},
	"3.6.4111459": {
		"cmake-3.6.4111459-linux-x86_64.zip",
		"",
		"cmake-3.6.4111459-windows-x86_64.zip",
	},
}

// GetCMakeDownloadURLs gets CMake download URL list
// Parameters:
// - version: CMake version number
// - platform: target platform
// Returns:
// - string: download URL
// - error: error message if any
func GetCMakeDownloadURLs(version, platform string) (string, error) {
	if version == "" {
		return "", fmt.Errorf("CMake version cannot be empty")
	}

	// Check if version exists
	platforms, exists := cmakeDownloads[version]
	if !exists {
		return "", fmt.Errorf("CMake version not found: %s", version)
	}

	// Get index based on platform name
	var index int
	switch platform {
	case common.PlatformLinux:
		index = IndexLinux
	case common.PlatformMac:
		index = IndexMac
	case common.PlatformWindows:
		index = IndexWindows
	default:
		return "", fmt.Errorf("Unsupported platform: %s", platform)
	}

	// Get download URL for the platform
	baseURL := platforms[index]

	// Build complete download URL
	url := fmt.Sprintf("https://dl.google.com/android/repository/%s", baseURL)

	return url, nil
}

// GetAllCMakeVersions gets all supported CMake versions
// Returns:
// - []string: list of all supported version numbers
func GetAllCMakeVersions() []string {
	versions := make([]string, 0, len(cmakeDownloads))
	for version := range cmakeDownloads {
		versions = append(versions, version)
	}
	return versions
}

// GetPlatformsForVersion gets all platforms supported by the specified version
// Parameters:
// - version: CMake version number
// Returns:
// - []string: list of supported platforms
// - error: error message if any
func GetPlatformsForVersion(version string) ([]string, error) {
	// Check if version exists
	_, exists := cmakeDownloads[version]
	if !exists {
		return nil, fmt.Errorf("CMake version not found: %s", version)
	}

	// Return all platforms
	return []string{common.PlatformLinux, common.PlatformMac, common.PlatformWindows}, nil
}
