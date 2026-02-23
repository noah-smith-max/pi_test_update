package utils

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"pi/internal/common"
)

// GetRemoteVersion gets the remote version with caching
func GetRemoteVersion(currentDir string) (*common.VersionInfo, error) {
	// Check if already checked for updates (today) and cache file exists
	cachePath := filepath.Join(currentDir, "version_remote.json")
	if HasCheckedForUpdatesToday(currentDir) {
		if _, err := os.Stat(cachePath); err == nil {
			// Read from cache file
			body, err := os.ReadFile(cachePath)
			if err != nil {
				return nil, fmt.Errorf("failed to read version cache: %w", err)
			}

			var versionInfo common.VersionInfo
			if err := json.Unmarshal(body, &versionInfo); err != nil {
				return nil, fmt.Errorf("failed to unmarshal version cache: %w", err)
			}

			return &versionInfo, nil
		}
	}

	// Get version info from remote
	url := "https://raw.githubusercontent.com/noah-smith-max/pi_project/main/version.json"
	if common.CheckIsChina() {
		url = "https://cnb.cool/pi_star/pi_star_repo/-/git/raw/master/version.json"
	}
	resp, err := http.Get(url)
	if err != nil {
		return nil, fmt.Errorf("failed to get remote version: %w", err)
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("failed to read remote version body: %w", err)
	}

	var versionInfo common.VersionInfo
	if err := json.Unmarshal(body, &versionInfo); err != nil {
		return nil, fmt.Errorf("failed to unmarshal remote version: %w", err)
	}

	// Save to cache file
	if err := os.WriteFile(cachePath, body, 0644); err != nil {
		// Cache failure doesn't affect return result, only log error
		common.Log.Errorf("failed to write version cache: %v\n", err)
	}

	return &versionInfo, nil
}

func GetLocalVersion(currentDir string) (*common.VersionInfo, error) {
	localVersionPath := filepath.Join(currentDir, "version.json")

	// Check if local version.json exists
	if _, err := os.Stat(localVersionPath); os.IsNotExist(err) {
		return nil, fmt.Errorf("local version.json not found: %w", err)
	}

	body, err := os.ReadFile(localVersionPath)
	if err != nil {
		return nil, fmt.Errorf("failed to read local version.json: %w", err)
	}

	var versionInfo common.VersionInfo
	if err := json.Unmarshal(body, &versionInfo); err != nil {
		return nil, fmt.Errorf("failed to unmarshal local version.json: %w", err)
	}

	return &versionInfo, nil
}
