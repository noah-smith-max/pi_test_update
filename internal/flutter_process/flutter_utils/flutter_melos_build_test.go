package flutter_utils

import (
	"os"
	"path/filepath"
	"testing"
)

func TestFindFlutterDirsFromMelosWithBuildScripts(t *testing.T) {
	// Create临时测试目录
	tempDir := t.TempDir()

	// Create测试用的melos.yaml文件，只包含build任务
	melosContent := `name: melos 0.5.0
description: A monorepo management tool for Flutter/Dart projects.
scripts:
  build:example:apk:
    run: |
      cd example_flutter_app
      flutter build apk --debug
  build:app1:
    run: |
      cd app1
      flutter build apk --release
`
	melosPath := filepath.Join(tempDir, "melos.yaml")
	err := os.WriteFile(melosPath, []byte(melosContent), 0644)
	if err != nil {
		t.Fatalf("Failed to create melos.yaml: %v", err)
	}

	// Create测试用的flutter目录
	app1Dir := filepath.Join(tempDir, "app1")
	exampleFlutterAppDir := filepath.Join(tempDir, "example_flutter_app")

	// 为app1和example_flutter_app创建pubspec.yaml
	app1Pubspec := filepath.Join(app1Dir, "pubspec.yaml")
	exampleFlutterAppPubspec := filepath.Join(exampleFlutterAppDir, "pubspec.yaml")

	err = os.MkdirAll(app1Dir, 0755)
	if err != nil {
		t.Fatalf("Failed to create app1 directory: %v", err)
	}
	err = os.MkdirAll(exampleFlutterAppDir, 0755)
	if err != nil {
		t.Fatalf("Failed to create example_flutter_app directory: %v", err)
	}

	err = os.WriteFile(app1Pubspec, []byte("name: app1"), 0644)
	if err != nil {
		t.Fatalf("Failed to create app1 pubspec.yaml: %v", err)
	}
	err = os.WriteFile(exampleFlutterAppPubspec, []byte("name: example_flutter_app"), 0644)
	if err != nil {
		t.Fatalf("Failed to create example_flutter_app pubspec.yaml: %v", err)
	}

	// 测试查找flutter目录
	flutterDirs := FindFlutterDirsFromMelos(tempDir)
	expectedCount := 2 // app1和example_flutter_app（来自build任务）

	t.Logf("Found %d flutter dirs:", len(flutterDirs))
	for _, dir := range flutterDirs {
		t.Logf("  - %s", dir)
	}

	if len(flutterDirs) != expectedCount {
		t.Errorf("Test failed: expected %d flutter dirs, got %d", expectedCount, len(flutterDirs))
	} else {
		t.Logf("Test passed: found %d flutter dirs", len(flutterDirs))
	}
}
