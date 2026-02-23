package android_utils

import (
	"os"
	"testing"
)

// TestExtractPluginVersion 测试 ExtractPluginVersion 函数
func TestExtractPluginVersion(t *testing.T) {
	// 测试 build.gradle.ndk 文件
	testNdkFile := "test_files/build.gradle.ndk"
	ndkContent, err := os.ReadFile(testNdkFile)
	if err != nil {
		t.Fatalf("读取测试文件 %s 失败: %v", testNdkFile, err)
	}

	ndkResult := ExtractPluginVersion(string(ndkContent), nil)
	if len(ndkResult) < 2 {
		t.Fatalf("ExtractPluginVersion 返回结果长度不足，期望至少 2，实际为 %d", len(ndkResult))
	}

	// Check compileSdkVersion
	if ndkResult[0] == "" {
		t.Errorf("从 %s 中提取 compileSdkVersion 失败", testNdkFile)
	} else {
		t.Logf("从 %s 中提取的 compileSdkVersion: %s", testNdkFile, ndkResult[0])
	}

	// Check buildToolsVersion
	if ndkResult[1] == "" {
		t.Errorf("从 %s 中提取 buildToolsVersion 失败", testNdkFile)
	} else {
		t.Logf("从 %s 中提取的 buildToolsVersion: %s", testNdkFile, ndkResult[1])
	}

	// 测试 build.gradle.module.normal 文件
	testNormalFile := "test_files/build.gradle.module.normal"
	normalContent, err := os.ReadFile(testNormalFile)
	if err != nil {
		t.Fatalf("读取测试文件 %s 失败: %v", testNormalFile, err)
	}

	normalResult := ExtractPluginVersion(string(normalContent), nil)
	if len(normalResult) < 2 {
		t.Fatalf("ExtractPluginVersion 返回结果长度不足，期望至少 2，实际为 %d", len(normalResult))
	}

	// Check compileSdkVersion
	if normalResult[0] == "" {
		t.Errorf("从 %s 中提取 compileSdkVersion 失败", testNormalFile)
	} else {
		t.Logf("从 %s 中提取的 compileSdkVersion: %s", testNormalFile, normalResult[0])
	}

	// Check buildToolsVersion
	if normalResult[1] == "" {
		t.Errorf("从 %s 中提取 buildToolsVersion 失败", testNormalFile)
	} else {
		t.Logf("从 %s 中提取的 buildToolsVersion: %s", testNormalFile, normalResult[1])
	}

	// 测试 build.gradle.kts.ext 文件，并且在 versions 存在 compileSdkVersion:35 的情况下
	testKtsExtFile := "test_files/build.gradle.kts.ext"
	ktsExtContent, err := os.ReadFile(testKtsExtFile)
	if err != nil {
		t.Fatalf("读取测试文件 %s 失败: %v", testKtsExtFile, err)
	}

	// Create包含 compileSdkVersion:35 的 versions 映射
	versions := map[string]string{
		"compileSdkVersion": "35",
	}

	ktsExtResult := ExtractPluginVersion(string(ktsExtContent), versions)
	if len(ktsExtResult) < 2 {
		t.Fatalf("ExtractPluginVersion 返回结果长度不足，期望至少 2，实际为 %d", len(ktsExtResult))
	}

	// Check compileSdkVersion
	if ktsExtResult[0] == "" {
		t.Errorf("从 %s 中提取 compileSdkVersion 失败", testKtsExtFile)
	} else {
		t.Logf("从 %s 中提取的 compileSdkVersion: %s", testKtsExtFile, ktsExtResult[0])
	}

	// Check buildToolsVersion
	if ktsExtResult[1] == "" {
		t.Errorf("从 %s 中提取 buildToolsVersion 失败", testKtsExtFile)
	} else {
		t.Logf("从 %s 中提取的 buildToolsVersion: %s", testKtsExtFile, ktsExtResult[1])
	}
}
