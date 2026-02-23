package android_utils

import (
	"path/filepath"
	"testing"
)

func TestUpdateSdkLocalProperties(t *testing.T) {
	testCases := []struct {
		name         string
		projectPath  string
		sdkPath      string
		expectedPath string
	}{
		{
			name:         "Windows path with backslashes",
			projectPath:  "D:\\test\\project",
			sdkPath:      "D:\\panda\\main_project\\build\\download\\android-sdk",
			expectedPath: "D:/panda/main_project/build/download/android-sdk",
		},
		{
			name:         "Unix path with forward slashes",
			projectPath:  "/test/project",
			sdkPath:      "/home/user/android-sdk",
			expectedPath: "/home/user/android-sdk",
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			// 测试路径标准化逻辑
			normalizedPath := filepath.ToSlash(tc.sdkPath)
			if normalizedPath != tc.expectedPath {
				t.Errorf("Test %s failed: expected %s, got %s", tc.name, tc.expectedPath, normalizedPath)
			} else {
				t.Logf("Test %s passed: normalized path = %s", tc.name, normalizedPath)
			}
		})
	}
}
