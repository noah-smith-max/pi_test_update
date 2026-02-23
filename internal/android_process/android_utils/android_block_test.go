package android_utils

import (
	"os"
	"regexp"
	"strings"
	"testing"
)

// TestAndroidBlockDetection 测试android块检测逻辑
func TestAndroidBlockDetection(t *testing.T) {
	// 测试文件路径
	filePath := "/Users/kakusei/Documents/GitHub/panda_all/src/android_process/utils/test_files/build.gradle.kts.isAndroid"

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

	// 测试第37行的android块检测逻辑
	t.Run("Android块检测", func(t *testing.T) {
		// 直接使用第37行的检测逻辑
		hasAndroidBlock := regexp.MustCompile(`(?i)android\s*\{`).MatchString(contentStr)
		t.Logf("是否包含android块: %v", hasAndroidBlock)

		// Check是否包含configure<ApplicationExtension>块
		hasConfigureBlock := regexp.MustCompile(`(?i)configure\s*<\s*applicationextension\s*>\s*\{`).MatchString(contentStr)
		t.Logf("是否包含configure<ApplicationExtension>块: %v", hasConfigureBlock)

		// Check是否包含alias(libs.plugins.android.application)
		hasAliasAndroidPlugin := regexp.MustCompile(`(?i)alias\s*\(\s*libs\.plugins\.android\.application\s*\)`).MatchString(contentStr)
		t.Logf("是否包含alias(libs.plugins.android.application): %v", hasAliasAndroidPlugin)

		// Check文件编码和行尾
		t.Run("文件编码检查", func(t *testing.T) {
			// Check是否包含CRLF
			hasCRLF := strings.Contains(contentStr, "\r\n")
			t.Logf("是否包含CRLF行尾: %v", hasCRLF)

			// Check是否包含LF
			hasLF := strings.Contains(contentStr, "\n")
			t.Logf("是否包含LF行尾: %v", hasLF)

			// Check文件大小
			t.Logf("文件大小: %d 字节", len(contentStr))
		})
	})

	// 测试不同的android块模式
	t.Run("不同android块模式测试", func(t *testing.T) {
		testCases := []struct {
			name     string
			pattern  string
			expected bool
		}{
			{
				name:     "传统android块模式",
				pattern:  `(?i)android\s*\{`,
				expected: false, // 因为文件使用的是Kotlin DSL
			},
			{
				name:     "configure<ApplicationExtension>模式",
				pattern:  `(?i)configure\s*<\s*applicationextension\s*>\s*\{`,
				expected: true,
			},
			{
				name:     "alias(libs.plugins.android.application)模式",
				pattern:  `(?i)alias\s*\(\s*libs\.plugins\.android\.application\s*\)`,
				expected: true,
			},
		}

		for _, tc := range testCases {
			t.Run(tc.name, func(t *testing.T) {
				matched := regexp.MustCompile(tc.pattern).MatchString(contentStr)
				t.Logf("模式 '%s' 匹配结果: %v, 预期: %v", tc.pattern, matched, tc.expected)
			})
		}
	})

	// 测试正则表达式的平台一致性
	t.Run("正则表达式平台一致性测试", func(t *testing.T) {
		// 测试字符串
		testStrings := []string{
			"android {",                         // 基本android块
			"Android {",                         // 大写Android
			"android\t{",                        // 制表符
			"android  {  ",                      // 多个空格
			"  android {",                       // 前导空格
			"configure<ApplicationExtension> {", // Kotlin DSL风格
		}

		for _, testStr := range testStrings {
			// 测试传统android块检测
			androidBlockMatched := regexp.MustCompile(`(?i)android\s*\{`).MatchString(testStr)

			// 测试configure块检测
			configureBlockMatched := regexp.MustCompile(`(?i)configure\s*<\s*applicationextension\s*>\s*\{`).MatchString(testStr)

			t.Logf("测试字符串: '%s'", testStr)
			t.Logf("  android块检测: %v", androidBlockMatched)
			t.Logf("  configure块检测: %v", configureBlockMatched)
			t.Logf("")
		}
	})
}

// TestFileContentAnalysis 分析文件内容
func TestFileContentAnalysis(t *testing.T) {
	// 测试文件路径
	filePath := "/Users/kakusei/Documents/GitHub/panda_all/src/android_process/utils/test_files/build.gradle.kts.isAndroid"

	// 读取文件内容
	content, err := os.ReadFile(filePath)
	if err != nil {
		t.Fatalf("读取文件失败: %v", err)
	}

	contentStr := string(content)

	// 分析文件内容
	t.Run("文件内容分析", func(t *testing.T) {
		// 查找所有包含android的行
		lines := strings.Split(contentStr, "\n")
		for i, line := range lines {
			if strings.Contains(strings.ToLower(line), "android") {
				t.Logf("第%d行: %s", i+1, line)
			}
		}
	})
}
