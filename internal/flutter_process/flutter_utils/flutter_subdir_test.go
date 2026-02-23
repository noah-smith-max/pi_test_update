package flutter_utils

import (
	"os"
	"path/filepath"
	"testing"
)

func TestIsFlutterProjectWithSubdir(t *testing.T) {
	// Create临时测试目录
	tempDir := t.TempDir()

	// Create子目录，包含pubspec.yaml和lib文件夹
	subDir := filepath.Join(tempDir, "example_app")
	os.MkdirAll(subDir, 0755)
	os.MkdirAll(filepath.Join(subDir, "lib"), 0755)
	
	pubspecContent := `name: example_app
description: A test Flutter application

environment:
  sdk: ">=3.0.0 <4.0.0"

dependencies:
  flutter:
    sdk: flutter
`
	os.WriteFile(filepath.Join(subDir, "pubspec.yaml"), []byte(pubspecContent), 0644)

	// 测试：应该返回true
	result := isFlutterProjectWithSubdir(tempDir)
	if !result {
		t.Errorf("期望返回true，实际返回false")
	}

	t.Logf("测试通过！子目录检测正常工作")
}

func TestIsFlutterProjectWithoutSubdirLib(t *testing.T) {
	// Create临时测试目录
	tempDir := t.TempDir()

	// Create子目录，只有pubspec.yaml但没有lib文件夹
	subDir := filepath.Join(tempDir, "example_app")
	os.MkdirAll(subDir, 0755)
	
	pubspecContent := `name: example_app
description: A test Flutter application

environment:
  sdk: ">=3.0.0 <4.0.0"

dependencies:
  flutter:
    sdk: flutter
`
	os.WriteFile(filepath.Join(subDir, "pubspec.yaml"), []byte(pubspecContent), 0644)

	// 测试：应该返回false
	result := isFlutterProjectWithSubdir(tempDir)
	if result {
		t.Errorf("期望返回false，实际返回true")
	}

	t.Logf("测试通过！正确识别没有lib文件夹的子目录")
}

func TestIsFlutterProjectWithAPISubdir(t *testing.T) {
	// Create临时测试目录
	tempDir := t.TempDir()

	// Createapi子目录，包含pubspec.yaml和lib文件夹
	apiDir := filepath.Join(tempDir, "api")
	os.MkdirAll(apiDir, 0755)
	os.MkdirAll(filepath.Join(apiDir, "lib"), 0755)
	
	pubspecContent := `name: api
description: API package

environment:
  sdk: ">=3.0.0 <4.0.0"

dependencies:
  flutter:
    sdk: flutter
`
	os.WriteFile(filepath.Join(apiDir, "pubspec.yaml"), []byte(pubspecContent), 0644)

	// 测试：应该返回true（api目录在前面已经检查过了）
	result := isFlutterProjectWithSubdir(tempDir)
	if !result {
		t.Errorf("期望返回true，实际返回false")
	}

	t.Logf("测试通过！api子目录检测正常工作")
}

func TestIsFlutterProjectWithMultipleSubdirs(t *testing.T) {
	// Create临时测试目录
	tempDir := t.TempDir()

	// Create多个子目录
	// 第一个子目录：只有pubspec.yaml
	subDir1 := filepath.Join(tempDir, "package1")
	os.MkdirAll(subDir1, 0755)
	pubspecContent1 := `name: package1
description: Package 1

environment:
  sdk: ">=3.0.0 <4.0.0"

dependencies:
  flutter:
    sdk: flutter
`
	os.WriteFile(filepath.Join(subDir1, "pubspec.yaml"), []byte(pubspecContent1), 0644)

	// 第二个子目录：同时有pubspec.yaml和lib文件夹
	subDir2 := filepath.Join(tempDir, "package2")
	os.MkdirAll(subDir2, 0755)
	os.MkdirAll(filepath.Join(subDir2, "lib"), 0755)
	pubspecContent2 := `name: package2
description: Package 2

environment:
  sdk: ">=3.0.0 <4.0.0"

dependencies:
  flutter:
    sdk: flutter
`
	os.WriteFile(filepath.Join(subDir2, "pubspec.yaml"), []byte(pubspecContent2), 0644)

	// 测试：应该返回true（因为package2同时有pubspec.yaml和lib）
	result := isFlutterProjectWithSubdir(tempDir)
	if !result {
		t.Errorf("期望返回true，实际返回false")
	}

	t.Logf("测试通过！多个子目录检测正常工作")
}

func TestIsFlutterProjectWithExamplesSubdir(t *testing.T) {
	// Create临时测试目录
	tempDir := t.TempDir()

	// Createexamples子目录，包含pubspec.yaml和lib文件夹
	examplesDir := filepath.Join(tempDir, "examples")
	os.MkdirAll(examplesDir, 0755)
	
	exampleAppDir := filepath.Join(examplesDir, "example_app")
	os.MkdirAll(exampleAppDir, 0755)
	os.MkdirAll(filepath.Join(exampleAppDir, "lib"), 0755)
	
	pubspecContent := `name: example_app
description: A test Flutter application

environment:
  sdk: ">=3.0.0 <4.0.0"

dependencies:
  flutter:
    sdk: flutter
`
	os.WriteFile(filepath.Join(exampleAppDir, "pubspec.yaml"), []byte(pubspecContent), 0644)

	// 测试：应该返回true（examples/example_app同时有pubspec.yaml和lib）
	result := isFlutterProjectWithSubdir(tempDir)
	if !result {
		t.Errorf("期望返回true，实际返回false")
	}

	t.Logf("测试通过！examples子目录检测正常工作")
}

// isFlutterProjectWithSubdir 检查子文件夹，查找包含pubspec.yaml和lib文件夹的子目录
func isFlutterProjectWithSubdir(projectPath string) bool {
	// Check子文件夹，查找包含pubspec.yaml和lib文件夹的子目录
	entries, err := os.ReadDir(projectPath)
	if err == nil {
		for _, entry := range entries {
			if entry.IsDir() {
				subDirPath := filepath.Join(projectPath, entry.Name())
				// Skipapi目录，已经检查过了
				if entry.Name() == "api" {
					continue
				}
				// Check子目录中是否同时存在pubspec.yaml和lib文件夹
				subPubspecPath := filepath.Join(subDirPath, "pubspec.yaml")
				subLibDir := filepath.Join(subDirPath, "lib")
				if _, err := os.Stat(subPubspecPath); err == nil {
					if _, err := os.Stat(subLibDir); err == nil {
						return true
					}
				}
			}
		}
	}

	return false
}