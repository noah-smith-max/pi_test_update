package android_utils

import (
	"io/ioutil"
	"regexp"
	"testing"
)

func TestParseExtReferences(t *testing.T) {
	// 测试用例1: 直接变量引用格式
	content1 := `compileSdkVersion _compileSdkVersion
buildToolsVersion _buildToolsVersion`
	versions1 := map[string]string{
		"_compileSdkVersion": "35",
		"_buildToolsVersion": "35.0.0",
	}
	targetParams := []string{"compileSdkVersion", "buildToolsVersion"}

	result1 := parseExtReferences(content1, versions1, targetParams)
	if result1[0] != "35" {
		t.Errorf("Expected compileSdkVersion to be 35, got %s", result1[0])
	}
	if result1[1] != "35.0.0" {
		t.Errorf("Expected buildToolsVersion to be 35.0.0, got %s", result1[1])
	}

	// 测试用例2: ext引用格式
	content2 := `compileSdkVersion ext.compileSdk
buildToolsVersion ext.buildTools`
	versions2 := map[string]string{
		"compileSdk": "34",
		"buildTools": "34.0.0",
	}

	result2 := parseExtReferences(content2, versions2, targetParams)
	if result2[0] != "34" {
		t.Errorf("Expected compileSdkVersion to be 34, got %s", result2[0])
	}
	if result2[1] != "34.0.0" {
		t.Errorf("Expected buildToolsVersion to be 34.0.0, got %s", result2[1])
	}

	// 测试用例3: project.properties格式
	content3 := `compileSdkVersion project.properties.compileSdkVersion.toInteger()
buildToolsVersion project.properties.buildToolsVersion`
	versions3 := map[string]string{
		"compileSdkVersion": "33",
		"buildToolsVersion": "33.0.0",
	}

	result3 := parseExtReferences(content3, versions3, targetParams)
	if result3[0] != "33" {
		t.Errorf("Expected compileSdkVersion to be 33, got %s", result3[0])
	}
	if result3[1] != "33.0.0" {
		t.Errorf("Expected buildToolsVersion to be 33.0.0, got %s", result3[1])
	}

	// 测试用例4: rootProject.extra格式
	content4 := `compileSdkVersion = rootProject.extra["compileSdkVersion"] as Int
buildToolsVersion = rootProject.extra["buildToolsVersion"] as String`
	versions4 := map[string]string{
		"compileSdkVersion": "32",
		"buildToolsVersion": "32.0.0",
	}

	result4 := parseExtReferences(content4, versions4, targetParams)
	if result4[0] != "32" {
		t.Errorf("Expected compileSdkVersion to be 32, got %s", result4[0])
	}
	if result4[1] != "32.0.0" {
		t.Errorf("Expected buildToolsVersion to be 32.0.0, got %s", result4[1])
	}
}

func TestExtractVersionWithDefaultPatterns(t *testing.T) {
	// 测试用例1: compileSdkVersion(36)格式（来自build.gradle.module.normal2）
	content1 := `android {
    compileSdkVersion(36)
    // https://developer.android.com/studio/build/configure-app-module
    namespace 'com.celzero.bravedns'

    defaultConfig {
        applicationId "com.celzero.bravedns"
        minSdkVersion(23)
        targetSdkVersion 35
        testInstrumentationRunner "androidx.test.runner.AndroidJUnitRunner"
    }
}`

	result1 := ExtractVersionWithDefaultPatterns(content1)
	if result1[0] != "36" {
		t.Errorf("Expected compileSdkVersion to be 36, got %s", result1[0])
	}

	// 测试用例2: compileSdkVersion 31格式
	content2 := `android {
    compileSdkVersion 31
    buildToolsVersion "31.0.0"
}`

	result2 := ExtractVersionWithDefaultPatterns(content2)
	if result2[0] != "31" {
		t.Errorf("Expected compileSdkVersion to be 31, got %s", result2[0])
	}
	if result2[1] != "31.0.0" {
		t.Errorf("Expected buildToolsVersion to be 31.0.0, got %s", result2[1])
	}

	// 测试用例3: compileSdkVersion = 32格式
	content3 := `android {
    compileSdkVersion = 32
    buildToolsVersion = "32.0.0"
}`

	result3 := ExtractVersionWithDefaultPatterns(content3)
	if result3[0] != "32" {
		t.Errorf("Expected compileSdkVersion to be 32, got %s", result3[0])
	}

	// 测试用例4: compileSdk { version = release(36) }格式（来自build.gradle.module.normal3）
	content4 := `android {
    namespace 'com.qmdeve.blurview.demo'
    compileSdk { version = release(36) }

    defaultConfig {
        applicationId "com.qmdeve.blurview.demo"
        minSdk { version = release(21) }
        targetSdk { version = release(36) }
        versionCode 1
        versionName VERSION
    }
}`

	result4 := ExtractVersionWithDefaultPatterns(content4)
	if result4[0] != "36" {
		t.Errorf("Expected compileSdkVersion to be 36, got %s", result4[0])
	}
}

func TestExtractVersionFromBuildGradleModuleNormal2(t *testing.T) {
	// 读取build.gradle.module.normal2文件的内容
	filePath := "test_files/build.gradle.module.normal2"
	content, err := ioutil.ReadFile(filePath)
	if err != nil {
		t.Fatalf("Failed to read file %s: %v", filePath, err)
	}

	// 调用ExtractVersionWithDefaultPatterns函数解析版本信息
	result := ExtractVersionWithDefaultPatterns(string(content))

	// Validate解析结果
	if result[0] != "36" {
		t.Errorf("Expected compileSdkVersion to be 36, got %s", result[0])
	} else {
		t.Logf("Successfully parsed compileSdkVersion: %s", result[0])
	}

	// 打印解析结果
	t.Logf("Parse result: compileSdkVersion=%s, buildToolsVersion=%s", result[0], result[1])
}

func TestExtractVersionFromBuildGradleModuleNormal3(t *testing.T) {
	// 读取build.gradle.module.normal3文件的内容
	filePath := "test_files/build.gradle.module.normal3"
	content, err := ioutil.ReadFile(filePath)
	if err != nil {
		t.Fatalf("Failed to read file %s: %v", filePath, err)
	}

	// 调用ExtractVersionWithDefaultPatterns函数解析版本信息
	result := ExtractVersionWithDefaultPatterns(string(content))

	// Validate解析结果
	if result[0] != "36" {
		t.Errorf("Expected compileSdkVersion to be 36, got %s", result[0])
	} else {
		t.Logf("Successfully parsed compileSdkVersion: %s", result[0])
	}

	// 打印解析结果
	t.Logf("Parse result: compileSdkVersion=%s, buildToolsVersion=%s", result[0], result[1])
}

func TestParseExtBlockFromBuildGradleMain(t *testing.T) {
	// 读取build.gradle.main文件的内容
	filePath := "test_files/build.gradle.main"
	content, err := ioutil.ReadFile(filePath)
	if err != nil {
		t.Fatalf("Failed to read file %s: %v", filePath, err)
	}

	contentStr := string(content)
	parsedResult := make(map[string]string)

	// 匹配 key = value 格式，支持数字或带引号的字符串
	keyValuePattern := regexp.MustCompile(`([a-zA-Z0-9_]+)\s*=\s*(\d+|"[^"]*"|'[^']*')`)
	matches := keyValuePattern.FindAllStringSubmatch(contentStr, -1)

	for _, match := range matches {
		if len(match) > 2 {
			key := match[1]
			value := match[2]
			// 清理引号
			value = regexp.MustCompile(`^["']|["']$`).ReplaceAllString(value, "")
			parsedResult[key] = value
		}
	}

	// Validate解析结果
	if parsedResult["_compileSdkVersion"] != "29" {
		t.Errorf("Expected _compileSdkVersion to be 29, got %s", parsedResult["_compileSdkVersion"])
	} else {
		t.Logf("Successfully parsed _compileSdkVersion: %s", parsedResult["_compileSdkVersion"])
	}

	if parsedResult["_targetSdkVersion"] != "29" {
		t.Errorf("Expected _targetSdkVersion to be 29, got %s", parsedResult["_targetSdkVersion"])
	} else {
		t.Logf("Successfully parsed _targetSdkVersion: %s", parsedResult["_targetSdkVersion"])
	}

	if parsedResult["objectboxVersion"] != "2.6.0" {
		t.Errorf("Expected objectboxVersion to be 2.6.0, got %s", parsedResult["objectboxVersion"])
	} else {
		t.Logf("Successfully parsed objectboxVersion: %s", parsedResult["objectboxVersion"])
	}

	// 打印所有解析结果
	t.Logf("All parsed variables: %v", parsedResult)
}
