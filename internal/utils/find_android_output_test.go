package utils

import (
	"testing"
)

func TestGetFlutterApkFile(t *testing.T) {
	// Test cases
	testCases := []struct {
		name          string
		projectPath   string
		expectedCount int
	}{
		{
			name:          "app_rhyme project",
			projectPath:   "D:\\git_project\\flutter_android_p\\app_rhyme",
			expectedCount: 1,
		},
	}

	// Execute test cases
	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			apkFiles := GetFlutterApkFile(tc.projectPath)
			if len(apkFiles) < tc.expectedCount {
				t.Errorf("Test %s failed: expected at least %d APK files, got %d", tc.name, tc.expectedCount, len(apkFiles))
			} else {
				t.Logf("Test %s passed: found %d APK files", tc.name, len(apkFiles))
				for _, apk := range apkFiles {
					t.Logf("  - %s", apk)
				}
			}
		})
	}
}
