package utils

import (
	"pi/internal/common"
	"regexp"
	"testing"
)

// TestExtractFromFile tests extracting distributionUrl from gradle-wrapper.properties file
func TestExtractFromFile(t *testing.T) {
	// Test file path
	testFilePath := "test_file/gradle-wrapper.properties"

	// Regular expression for matching distributionUrl
	distributionURLRegex := regexp.MustCompile(`distributionUrl=(.+)`) // Match distributionUrl line

	// Define extraction items
	extractItems := []common.ExtractItem{
		{
			Key:      common.KeyDistributionURL,
			Patterns: []*regexp.Regexp{distributionURLRegex},
		},
	}

	// Call ExtractFromFile function
	results, err := ExtractValuesFromFileByKeyAndPatterns(testFilePath, extractItems)
	if err != nil {
		t.Errorf("ExtractFromFile failed: %v", err)
		return
	}

	// Verify extracted information
	distributionUrl, exists := results[common.KeyDistributionURL]
	if !exists {
		t.Errorf("Expected to find distributionUrl in results, but it was not found")
		return
	}

	// Verify extracted value is not empty
	if distributionUrl == "" {
		t.Errorf("Expected distributionUrl to be non-empty, but it was empty")
		return
	}

	// Print extracted information
	t.Logf("ExtractFromFile test passed:")
	t.Logf("  distributionUrl: %s", distributionUrl)
}
