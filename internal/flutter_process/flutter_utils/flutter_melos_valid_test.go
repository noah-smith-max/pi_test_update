package flutter_utils

import (
	"os"
	"path/filepath"
	"testing"
)

func TestIsValidFlutterDir(t *testing.T) {
	// Create临时测试目录
	tempDir := t.TempDir()

	// 测试用例
	testCases := []struct {
		name          string
		createAndroid  bool
		createPubspec bool
		expected      bool
	}{
		{
			name:          "有效的flutter目录（有android和pubspec.yaml）",
			createAndroid:  true,
			createPubspec: true,
			expected:      true,
		},
		{
			name:          "无效的flutter目录（只有android）",
			createAndroid:  true,
			createPubspec: false,
			expected:      false,
		},
		{
			name:          "无效的flutter目录（只有pubspec.yaml）",
			createAndroid:  false,
			createPubspec: true,
			expected:      false,
		},
		{
			name:          "无效的flutter目录（没有android和pubspec.yaml）",
			createAndroid:  false,
			createPubspec: false,
			expected:      false,
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			// Create测试目录
			testDir := filepath.Join(tempDir, tc.name)
			err := os.MkdirAll(testDir, 0755)
			if err != nil {
				t.Fatalf("Failed to create test directory: %v", err)
			}

			// 根据测试用例创建android目录
			if tc.createAndroid {
				androidDir := filepath.Join(testDir, "android")
				err = os.MkdirAll(androidDir, 0755)
				if err != nil {
					t.Fatalf("Failed to create android directory: %v", err)
				}
			}

			// 根据测试用例创建pubspec.yaml文件
			if tc.createPubspec {
				pubspecPath := filepath.Join(testDir, "pubspec.yaml")
				err = os.WriteFile(pubspecPath, []byte("name: test"), 0644)
				if err != nil {
					t.Fatalf("Failed to create pubspec.yaml: %v", err)
				}
			}

			// 测试IsValidFlutterDir函数
			result := IsValidFlutterDir(testDir)
			if result != tc.expected {
				t.Errorf("Test %s failed: expected %v, got %v", tc.name, tc.expected, result)
			} else {
				t.Logf("Test %s passed: IsValidFlutterDir = %v", tc.name, result)
			}
		})
	}
}
