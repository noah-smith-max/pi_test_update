package utils

import (
	"fmt"
	"pi/internal/common"
	"strings"
)

// GetDownloadURLs generates download URLs based on input base URL template and parameters
// Parameters:
// - mirrorUrl: Base URL template with placeholder %s
// Returns:
// - []string: Slice containing Tencent mirror URL and Google official URL
// - error: Error message if any
func GetDownloadURLs(mirrorUrl string) ([]string, error) {
	if mirrorUrl == "" {
		return nil, fmt.Errorf("template URL cannot be empty")
	}

	// Generate Google official URL
	googleUrl := strings.Replace(mirrorUrl, "https://mirrors.cloud.tencent.com/AndroidSDK",
		"https://dl.google.com/android/repository", 1)
	if common.CheckIsChina() {
		return []string{mirrorUrl, googleUrl}, nil
	} else {
		return []string{googleUrl}, nil
	}
}
