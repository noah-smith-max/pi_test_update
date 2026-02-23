package android_utils

import (
	"os"
	"testing"
)

// TestIsAndroidModule 测试IsAndroidModule函数
func TestIsAndroidModule(t *testing.T) {
	tests := []struct {
		name     string
		filePath string
		want     bool
	}{
		{
			name:     "build.gradle.kts.isAndroid文件",
			filePath: "/Users/kakusei/Documents/GitHub/panda_all/src/android_process/utils/test_files/build.gradle.kts.isAndroid",
			want:     true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Check文件是否存在
			if _, err := os.Stat(tt.filePath); os.IsNotExist(err) {
				t.Fatalf("文件不存在: %s", tt.filePath)
			}

			// 读取文件内容
			content, err := os.ReadFile(tt.filePath)
			if err != nil {
				t.Fatalf("读取文件失败: %v", err)
			}

			// 调用IsAndroidModule函数
			got := IsAndroidModule(string(content))

			// Validate结果
			if got != tt.want {
				t.Errorf("IsAndroidModule() = %v, want %v", got, tt.want)
			} else {
				t.Logf("✓ 测试通过: %s 是Android模块", tt.name)
			}
		})
	}
}

// TestIsAndroidModuleWithAndroidPlugin 测试包含Android插件的文件
func TestIsAndroidModuleWithAndroidPlugin(t *testing.T) {
	// 包含Android应用插件的build.gradle内容
	androidAppContent := `
apply plugin: 'com.android.application'

android {
    compileSdkVersion 30
    defaultConfig {
        applicationId "com.example.test"
        minSdkVersion 21
        targetSdkVersion 30
        versionCode 1
        versionName "1.0"
    }
}
`

	// 包含Android库插件的build.gradle内容
	androidLibContent := `
plugins {
    id 'com.android.library'
}

android {
    compileSdkVersion 30
    defaultConfig {
        minSdkVersion 21
        targetSdkVersion 30
        versionCode 1
        versionName "1.0"
    }
}
`

	// 测试Android应用插件
	if !IsAndroidModule(androidAppContent) {
		t.Errorf("IsAndroidModule() 应该识别包含com.android.application插件的文件")
	} else {
		t.Logf("✓ 测试通过: 识别包含com.android.application插件的文件")
	}

	// 测试Android库插件
	if !IsAndroidModule(androidLibContent) {
		t.Errorf("IsAndroidModule() 应该识别包含com.android.library插件的文件")
	} else {
		t.Logf("✓ 测试通过: 识别包含com.android.library插件的文件")
	}
}

// TestIsAndroidModuleWithAndroidBlock 测试包含android块的文件
func TestIsAndroidModuleWithAndroidBlock(t *testing.T) {
	// 包含android块的内容
	androidBlockContent := `
android {
    compileSdkVersion 30
    defaultConfig {
        applicationId "com.example.test"
        minSdkVersion 21
        targetSdkVersion 30
    }
}
`

	if !IsAndroidModule(androidBlockContent) {
		t.Errorf("IsAndroidModule() 应该识别包含android块的文件")
	} else {
		t.Logf("✓ 测试通过: 识别包含android块的文件")
	}
}

// TestIsAndroidModuleWithNonAndroidFile 测试非Android文件
func TestIsAndroidModuleWithNonAndroidFile(t *testing.T) {
	// 非Android文件内容
	nonAndroidContent := `
plugins {
    id 'java'
}

group 'com.example'
version '1.0-SNAPSHOT'

dependencies {
    testImplementation 'org.junit.jupiter:junit-jupiter-api:5.8.1'
    testRuntimeOnly 'org.junit.jupiter:junit-jupiter-engine:5.8.1'
}
`

	if IsAndroidModule(nonAndroidContent) {
		t.Errorf("IsAndroidModule() 不应该将非Android文件识别为Android模块")
	} else {
		t.Logf("✓ 测试通过: 正确识别非Android文件")
	}
}
