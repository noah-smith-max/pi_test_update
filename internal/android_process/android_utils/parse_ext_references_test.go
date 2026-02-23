package android_utils

import (
	"os"
	"testing"
)

// TestParseExtReferencesWithCompileSdk 测试parseExtReferences函数在_compileSdkVersion有值时获取compileSdk版本号
func TestParseExtReferencesWithCompileSdk(t *testing.T) {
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

	// Create版本映射，设置_compileSdkVersion的值
	versions := map[string]string{
		"_compileSdkVersion": "35", // 设置_compileSdkVersion的值为35
		"_targetSdkVersion":  "33", // 设置_targetSdkVersion的值为33
		"objectboxVersion":   "5.1.0", // 设置objectboxVersion的值为5.1.0
	}

	// 测试目标参数
	targetParams := []string{"compileSdk", "targetSdk"}

	// 调用parseExtReferences函数
	result := parseExtReferences(contentStr, versions, targetParams)

	// Validate结果
	if len(result) < 1 {
		t.Fatalf("结果长度不足")
	}

	// ValidatecompileSdk的版本号
	compileSdkVersion := result[0]
	if compileSdkVersion == "" {
		t.Errorf("未提取到compileSdk的版本号")
	} else if compileSdkVersion != "35" {
		t.Errorf("compileSdk的版本号不匹配: 期望 '35', 实际 '%s'", compileSdkVersion)
	} else {
		t.Logf("✓ 成功提取: compileSdk = %s", compileSdkVersion)
	}

	// ValidatetargetSdk的版本号
	if len(result) >= 2 {
		targetSdkVersion := result[1]
		if targetSdkVersion == "" {
			t.Errorf("未提取到targetSdk的版本号")
		} else if targetSdkVersion != "33" {
			t.Errorf("targetSdk的版本号不匹配: 期望 '33', 实际 '%s'", targetSdkVersion)
		} else {
			t.Logf("✓ 成功提取: targetSdk = %s", targetSdkVersion)
		}
	}
}

// TestParseExtReferencesWithoutCompileSdkValue 测试parseExtReferences函数在_compileSdkVersion无值时的行为
func TestParseExtReferencesWithoutCompileSdkValue(t *testing.T) {
	// 测试文件路径
	filePath := "/Users/kakusei/Documents/GitHub/panda_all/src/android_process/utils/test_files/build.gradle.kts.module.compile"

	// 读取文件内容
	content, err := os.ReadFile(filePath)
	if err != nil {
		t.Fatalf("读取文件失败: %v", err)
	}

	contentStr := string(content)

	// Create版本映射，不设置_compileSdkVersion的值
	versions := map[string]string{
		// _compileSdkVersion 未设置
		"_targetSdkVersion": "33",
		"objectboxVersion":  "5.1.0",
	}

	// 测试目标参数
	targetParams := []string{"compileSdk"}

	// 调用parseExtReferences函数
	result := parseExtReferences(contentStr, versions, targetParams)

	// Validate结果
	if len(result) < 1 {
		t.Fatalf("结果长度不足")
	}

	// ValidatecompileSdk的版本号（应该为空，因为_compileSdkVersion无值）
	compileSdkVersion := result[0]
	if compileSdkVersion != "" {
		t.Errorf("当_compileSdkVersion无值时，compileSdk的版本号应该为空，实际为 '%s'", compileSdkVersion)
	} else {
		t.Logf("✓ 正确处理: 当_compileSdkVersion无值时，compileSdk的版本号为空")
	}
}
