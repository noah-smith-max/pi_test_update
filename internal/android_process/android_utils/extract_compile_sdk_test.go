package android_utils

import (
	"os"
	"testing"
)

// TestExtractCompileSdkFromModuleFile 测试从build.gradle.kts.module.compile文件中提取compileSdk版本号的完整流程
func TestExtractCompileSdkFromModuleFile(t *testing.T) {
	// 测试文件路径
	filePath := "/Users/kakusei/Documents/GitHub/panda_all/src/android_process/utils/test_files/build.gradle.kts.module.compile"

	// Check文件是否存在
	if _, err := os.Stat(filePath); os.IsNotExist(err) {
		t.Fatalf("文件不存在: %s", filePath)
	}

	// 读取文件内容
	content, err := os.ReadFile(filePath)
	if err != nil {
		t.Fatalf("读取文件失败: %v", err)
	}

	contentStr := string(content)

	// 测试1：模拟完整的版本提取流程
	t.Run("完整版本提取流程", func(t *testing.T) {
		// Create版本映射，模拟从根项目或其他地方获取的值
		versions := map[string]string{
			"_compileSdkVersion": "35",
			"_targetSdkVersion":  "33",
			"objectboxVersion":   "5.1.0",
		}

		// 目标参数
		targetParams := []string{"compileSdk", "targetSdk"}

		// 调用parseExtReferences函数
		result := parseExtReferences(contentStr, versions, targetParams)

		// Validate结果
		if len(result) != len(targetParams) {
			t.Errorf("结果长度不匹配: 期望 %d, 实际 %d", len(targetParams), len(result))
		}

		// ValidatecompileSdk版本
		if result[0] != "35" {
			t.Errorf("compileSdk版本不匹配: 期望 '35', 实际 '%s'", result[0])
		} else {
			t.Logf("✓ compileSdk版本提取成功: %s", result[0])
		}

		// ValidatetargetSdk版本
		if result[1] != "33" {
			t.Errorf("targetSdk版本不匹配: 期望 '33', 实际 '%s'", result[1])
		} else {
			t.Logf("✓ targetSdk版本提取成功: %s", result[1])
		}
	})

	// 测试2：测试文件内容的语法正确性
	t.Run("文件内容语法分析", func(t *testing.T) {
		// Check文件是否包含必要的Android配置
		if !containsSubstring(contentStr, "android {") {
			t.Error("文件不包含android配置块")
		}

		if !containsSubstring(contentStr, "compileSdk = _compileSdkVersion") {
			t.Error("文件不包含compileSdk = _compileSdkVersion配置")
		}

		if !containsSubstring(contentStr, "targetSdk = _targetSdkVersion") {
			t.Error("文件不包含targetSdk = _targetSdkVersion配置")
		}

		// Check是否包含变量声明
		if !containsSubstring(contentStr, "val _compileSdkVersion: Int by rootProject.extra") {
			t.Error("文件不包含_compileSdkVersion变量声明")
		}

		if !containsSubstring(contentStr, "val _targetSdkVersion: Int by rootProject.extra") {
			t.Error("文件不包含_targetSdkVersion变量声明")
		}

		t.Log("✓ 文件内容语法分析通过")
	})

	// 测试3：测试不同目标参数的提取
	t.Run("测试不同目标参数", func(t *testing.T) {
		versions := map[string]string{
			"_compileSdkVersion": "35",
			"_targetSdkVersion":  "33",
		}

		// 测试只提取compileSdk
		singleResult := parseExtReferences(contentStr, versions, []string{"compileSdk"})
		if len(singleResult) != 1 || singleResult[0] != "35" {
			t.Error("单独提取compileSdk失败")
		} else {
			t.Logf("✓ 单独提取compileSdk成功: %s", singleResult[0])
		}

		// 测试只提取targetSdk
		singleResult2 := parseExtReferences(contentStr, versions, []string{"targetSdk"})
		if len(singleResult2) != 1 || singleResult2[0] != "33" {
			t.Error("单独提取targetSdk失败")
		} else {
			t.Logf("✓ 单独提取targetSdk成功: %s", singleResult2[0])
		}
	})
}

// containsSubstring 检查字符串是否包含子字符串
func containsSubstring(s, substr string) bool {
	return len(s) >= len(substr) && findSubstring(s, substr) != -1
}

// findSubstring 查找子字符串的位置
func findSubstring(s, substr string) int {
	if len(substr) == 0 {
		return 0
	}
	if len(s) < len(substr) {
		return -1
	}

	for i := 0; i <= len(s)-len(substr); i++ {
		if s[i:i+len(substr)] == substr {
			return i
		}
	}
	return -1
}
