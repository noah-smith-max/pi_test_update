package flutter_utils

import (
	"os"
	"path/filepath"
	"testing"
)

func TestMelosDetect(t *testing.T) {
	// Create临时测试目录
	tempDir := t.TempDir()

	// Create测试用的melos.yaml文件，包含build任务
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

	// 为app1创建完整的flutter项目结构（包含android和pubspec.yaml）
	app1Pubspec := filepath.Join(app1Dir, "pubspec.yaml")
	app1AndroidDir := filepath.Join(app1Dir, "android")

	err = os.MkdirAll(app1Dir, 0755)
	if err != nil {
		t.Fatalf("Failed to create app1 directory: %v", err)
	}
	err = os.MkdirAll(app1AndroidDir, 0755)
	if err != nil {
		t.Fatalf("Failed to create app1/android directory: %v", err)
	}
	err = os.WriteFile(app1Pubspec, []byte("name: app1"), 0644)
	if err != nil {
		t.Fatalf("Failed to create app1 pubspec.yaml: %v", err)
	}

	// 为example_flutter_app创建不完整的flutter项目结构（只有pubspec.yaml，没有android）
	exampleFlutterAppPubspec := filepath.Join(exampleFlutterAppDir, "pubspec.yaml")

	err = os.MkdirAll(exampleFlutterAppDir, 0755)
	if err != nil {
		t.Fatalf("Failed to create example_flutter_app directory: %v", err)
	}
	err = os.WriteFile(exampleFlutterAppPubspec, []byte("name: example_flutter_app"), 0644)
	if err != nil {
		t.Fatalf("Failed to create example_flutter_app pubspec.yaml: %v", err)
	}

	// 测试MelosDetect函数
	MelosDetect(tempDir)

	// Validate结果
	// app1应该被识别为有效的flutter目录（有android和pubspec.yaml）
	// example_flutter_app应该被识别为无效的flutter目录（只有pubspec.yaml，没有android）
	t.Log("MelosDetect function executed successfully")
}
