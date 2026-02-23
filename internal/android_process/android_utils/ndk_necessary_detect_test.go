package android_utils

import (
	"os"
	"path/filepath"
	"testing"
)

// TestIsNDKRequiredWithNDKClosure 测试包含ndk闭包的情况
func TestIsNDKRequiredWithNDKClosure(t *testing.T) {
	// 构建测试文件路径
	testFilePath := "test_files/build.gradle.ndk"
	if _, err := os.Stat(testFilePath); err != nil {
		// 如果在当前目录找不到，尝试使用绝对路径
		testFilePath = filepath.Join(filepath.Dir(os.Args[0]), "test_files", "build.gradle.ndk")
		if _, err := os.Stat(testFilePath); err != nil {
			t.Skipf("测试文件不存在: %s\n", testFilePath)
		}
	}

	// 读取测试文件内容
	content, err := os.ReadFile(testFilePath)
	if err != nil {
		t.Errorf("读取测试文件失败: %v\n", err)
		return
	}

	result := IsNDKRequired(string(content))
	if !result {
		t.Errorf("期望需要NDK，但实际返回不需要")
	}
}

// TestIsNDKRequiredWithJniDebuggable 测试包含jniDebuggable配置的情况
func TestIsNDKRequiredWithJniDebuggable(t *testing.T) {
	// 测试内容包含jniDebuggable配置
	testContent := `
android {
    buildTypes {
        debug {
            jniDebuggable true
        }
    }
}
`

	result := IsNDKRequired(testContent)
	if !result {
		t.Errorf("期望需要NDK，但实际返回不需要")
	}
}

// TestIsNDKRequiredWithoutNDK 测试不包含NDK相关配置的情况
func TestIsNDKRequiredWithoutNDK(t *testing.T) {
	// 测试内容不包含NDK相关配置
	testContent := `
android {
    compileSdk 30
    defaultConfig {
        applicationId "com.example.app"
        minSdk 21
        targetSdk 30
    }
}
`

	result := IsNDKRequired(testContent)
	if result {
		t.Errorf("期望不需要NDK，但实际返回需要")
	}
}
