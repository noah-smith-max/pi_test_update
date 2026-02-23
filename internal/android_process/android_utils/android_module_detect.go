package android_utils

import (
	"regexp"
	"strings"
)

// Check是否是Android模块
func IsAndroidModule(contentStr string) bool {
	// Check是否有Android插件应用
	androidPluginPatterns := []string{
		`(?i)apply\s+plugin\s*:\s*['"]com\.android\.application['"]`,
		`(?i)apply\s+plugin\s*:\s*['"]com\.android\.library['"]`,
		`(?i)id\s*['"]com\.android\.application['"]`,
		`(?i)id\s*['"]com\.android\.library['"]`,
		`(?i)id\s*\(\s*['"]com\.android\.application['"]\s*\)`,
		`(?i)id\s*\(\s*['"]com\.android\.library['"]\s*\)`,
		`(?i)plugin\s*\{\s*id\s*\(\s*['"]com\.android\.application['"]\s*\)`,
		`(?i)plugin\s*\{\s*id\s*\(\s*['"]com\.android\.library['"]\s*\)`,
		`(?i)alias\s*\(\s*libs\.plugins\.android\.application\s*\)`,
		`(?i)alias\s*\(\s*libs\.plugins\.android\.library\s*\)`,
		`(?i)configure\s*<\s*applicationextension\s*>\s*\{`,
	}

	for _, pattern := range androidPluginPatterns {
		if regexp.MustCompile(pattern).MatchString(contentStr) {
			return true
		}
	}

	// 直接检查是否包含com.android.application字符串
	if strings.Contains(strings.ToLower(contentStr), "com.android.application") {
		return true
	}

	// Check是否有android块
	return regexp.MustCompile(`(?i)android\s*\{`).MatchString(contentStr)
}
