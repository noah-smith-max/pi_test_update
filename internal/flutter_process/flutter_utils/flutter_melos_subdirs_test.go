package flutter_utils

import (
	"os"
	"path/filepath"
	"testing"
)

func TestFindValidFlutterDirsInSubdirs(t *testing.T) {
	// Create临时测试目录
	tempDir := t.TempDir()

	// Create测试目录结构：
	// tempDir/
	//   ├── project1/
	//   │   ├── flutter_app1/ (有效的flutter项目：有android和pubspec.yaml)
	//   │   └── non_flutter/ (无效：没有android和pubspec.yaml)
	//   ├── project2/
	//   │   ├── flutter_app2/ (有效的flutter项目：有android和pubspec.yaml)
	//   │   └── only_pubspec/ (无效：只有pubspec.yaml)
	//   └── project3/
	//       ├── only_android/ (无效：只有android)
	//       └── empty/ (无效：空目录)

	// Createproject1/flutter_app1 (有效的flutter项目)
	project1FlutterApp1 := filepath.Join(tempDir, "project1", "flutter_app1")
	project1FlutterApp1Android := filepath.Join(project1FlutterApp1, "android")
	project1FlutterApp1Pubspec := filepath.Join(project1FlutterApp1, "pubspec.yaml")
	err := os.MkdirAll(project1FlutterApp1Android, 0755)
	if err != nil {
		t.Fatalf("Failed to create project1/flutter_app1/android: %v", err)
	}
	err = os.WriteFile(project1FlutterApp1Pubspec, []byte("name: flutter_app1"), 0644)
	if err != nil {
		t.Fatalf("Failed to create project1/flutter_app1/pubspec.yaml: %v", err)
	}

	// Createproject1/non_flutter (无效)
	project1NonFlutter := filepath.Join(tempDir, "project1", "non_flutter")
	err = os.MkdirAll(project1NonFlutter, 0755)
	if err != nil {
		t.Fatalf("Failed to create project1/non_flutter: %v", err)
	}

	// Createproject2/flutter_app2 (有效的flutter项目)
	project2FlutterApp2 := filepath.Join(tempDir, "project2", "flutter_app2")
	project2FlutterApp2Android := filepath.Join(project2FlutterApp2, "android")
	project2FlutterApp2Pubspec := filepath.Join(project2FlutterApp2, "pubspec.yaml")
	err = os.MkdirAll(project2FlutterApp2Android, 0755)
	if err != nil {
		t.Fatalf("Failed to create project2/flutter_app2/android: %v", err)
	}
	err = os.WriteFile(project2FlutterApp2Pubspec, []byte("name: flutter_app2"), 0644)
	if err != nil {
		t.Fatalf("Failed to create project2/flutter_app2/pubspec.yaml: %v", err)
	}

	// Createproject2/only_pubspec (无效)
	project2OnlyPubspec := filepath.Join(tempDir, "project2", "only_pubspec")
	project2OnlyPubspecPubspec := filepath.Join(project2OnlyPubspec, "pubspec.yaml")
	err = os.MkdirAll(project2OnlyPubspec, 0755)
	if err != nil {
		t.Fatalf("Failed to create project2/only_pubspec: %v", err)
	}
	err = os.WriteFile(project2OnlyPubspecPubspec, []byte("name: only_pubspec"), 0644)
	if err != nil {
		t.Fatalf("Failed to create project2/only_pubspec/pubspec.yaml: %v", err)
	}

	// Createproject3/only_android (无效)
	project3OnlyAndroid := filepath.Join(tempDir, "project3", "only_android")
	project3OnlyAndroidAndroid := filepath.Join(project3OnlyAndroid, "android")
	err = os.MkdirAll(project3OnlyAndroidAndroid, 0755)
	if err != nil {
		t.Fatalf("Failed to create project3/only_android/android: %v", err)
	}

	// Createproject3/empty (无效)
	project3Empty := filepath.Join(tempDir, "project3", "empty")
	err = os.MkdirAll(project3Empty, 0755)
	if err != nil {
		t.Fatalf("Failed to create project3/empty: %v", err)
	}

	// 测试FindValidFlutterDirsInSubdirs函数
	validDir := FindValidFlutterDirsInSubdirs(tempDir)

	t.Logf("Found valid flutter dir: %s", validDir)

	if validDir == "" {
		t.Errorf("Test failed: expected to find at least one valid flutter dir, got empty string")
	} else {
		t.Logf("Test passed: found valid flutter dir: %s", validDir)
	}
}
