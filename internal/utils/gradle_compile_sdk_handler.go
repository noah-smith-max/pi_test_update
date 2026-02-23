package utils

import (
	"regexp"
	"strings"
)

// AddUnifiedCompileSdkConfigGroovy adds unified compileSdkVersion configuration for Gradle files in Groovy DSL format
// Returns empty string and false when there are no actual changes
func AddUnifiedCompileSdkConfigGroovy(content string, compileSdkVersion string) (string, bool) {
	// Check if our unified compileSdkVersion configuration is already added
	// Look for afterEvaluate block containing "compileSdkVersion"
	sdkConfigRegex := regexp.MustCompile(`afterEvaluate\s*\{[\s\S]*?compileSdkVersion\s*\d+[\s\S]*?\}`)
	if sdkConfigRegex.MatchString(content) {
		// Similar configuration already added, no need to add again
		return "", false
	}

	// Find start position of first allprojects block
	allProjectsStart := "allprojects {"
	startIndex := strings.Index(content, allProjectsStart)
	if startIndex == -1 {
		// If no allprojects block exists, add at end of file
		allProjectsConfig := "\n// Add unified compileSdkVersion configuration for all projects\nallprojects {\n    afterEvaluate { project ->\n        if (project.hasProperty('android')) {\n            android {\n                // Force application of main project's SDK version\n                compileSdkVersion " + compileSdkVersion + "\n            }\n        }\n    }\n}\n"
		// Ensure file ends with newline
		if !strings.HasSuffix(content, "\n") {
			content += "\n"
		}
		newContent := content + allProjectsConfig
		return newContent, true
	}

	// Find complete content of allprojects block
	// Start from allprojects {, find matching closing bracket}
	bracketCount := 0
	endIndex := -1

	// Start searching after allprojects {
	searchStart := startIndex + len(allProjectsStart)

	for i := searchStart; i < len(content); i++ {
		if content[i] == '{' {
			bracketCount++
		} else if content[i] == '}' {
			if bracketCount == 0 {
				// Found matching closing bracket
				endIndex = i
				break
			}
			bracketCount--
		}
	}

	if endIndex == -1 {
		// If matching closing bracket cannot be found, add at end of file
		allProjectsConfig := "\n// Add unified compileSdkVersion configuration for all projects\nallprojects {\n    afterEvaluate { project ->\n        if (project.hasProperty('android')) {\n            android {\n                // Force application of main project's SDK version\n                compileSdkVersion " + compileSdkVersion + "\n            }\n        }\n    }\n}\n"
		// Ensure file ends with newline
		if !strings.HasSuffix(content, "\n") {
			content += "\n"
		}
		newContent := content + allProjectsConfig
		return newContent, true
	}

	// 准备要添加的afterEvaluate配置
	afterEvaluateConfig := "\n    afterEvaluate { project ->\n        if (project.hasProperty('android')) {\n            android {\n                // Force application of main project's SDK version\n                compileSdkVersion " + compileSdkVersion + "\n            }\n        }\n    }"

	// 将afterEvaluate配置添加到allprojects块的结束括号之前
	// 确保在结束括号前添加换行符，保持格式正确
	newContent := content[:endIndex] + afterEvaluateConfig + "\n" + content[endIndex:]

	// Ensure file ends with newline
	if !strings.HasSuffix(newContent, "\n") {
		newContent += "\n"
	}

	return newContent, true
}

// AddUnifiedCompileSdkConfigKts adds unified compileSdkVersion configuration for Gradle files in Kotlin DSL format
// Returns empty string and false when there are no actual changes
func AddUnifiedCompileSdkConfigKts(content string, compileSdkVersion string) (string, bool) {
	// Check if our unified compileSdkVersion configuration is already added
	// Look for afterEvaluate block containing "compileSdkVersion"
	sdkConfigRegex := regexp.MustCompile(`afterEvaluate\s*\{[\s\S]*?compileSdkVersion\s*\(\d+\)[\s\S]*?\}`)
	if sdkConfigRegex.MatchString(content) {
		// Similar configuration already added, no need to add again
		return "", false
	}

	// Find start position of first allprojects block
	allProjectsStart := "allprojects {"
	startIndex := strings.Index(content, allProjectsStart)
	if startIndex == -1 {
		// If no allprojects block exists, add at end of file
		allProjectsConfig := "\n// Add unified compileSdkVersion configuration for all projects\nallprojects {\n    afterEvaluate { project ->\n        if (project.hasProperty(\"android\")) {\n            android {\n                // Force application of main project's SDK version\n                compileSdkVersion(" + compileSdkVersion + ")\n            }\n        }\n    }\n}\n"
		// Ensure file ends with newline
		if !strings.HasSuffix(content, "\n") {
			content += "\n"
		}
		newContent := content + allProjectsConfig
		return newContent, true
	}

	// Find complete content of allprojects block
	// Start from allprojects {, find matching closing bracket}
	bracketCount := 0
	endIndex := -1

	// Start searching after allprojects {
	searchStart := startIndex + len(allProjectsStart)

	for i := searchStart; i < len(content); i++ {
		if content[i] == '{' {
			bracketCount++
		} else if content[i] == '}' {
			if bracketCount == 0 {
				// Found matching closing bracket
				endIndex = i
				break
			}
			bracketCount--
		}
	}

	if endIndex == -1 {
		// If matching closing bracket cannot be found, add at end of file
		allProjectsConfig := "\n// Add unified compileSdkVersion configuration for all projects\nallprojects {\n    afterEvaluate { project ->\n        if (project.hasProperty(\"android\")) {\n            android {\n                // Force application of main project's SDK version\n                compileSdkVersion(" + compileSdkVersion + ")\n            }\n        }\n    }\n}\n"
		// Ensure file ends with newline
		if !strings.HasSuffix(content, "\n") {
			content += "\n"
		}
		newContent := content + allProjectsConfig
		return newContent, true
	}

	// 准备要添加的afterEvaluate配置
	afterEvaluateConfig := "\n    afterEvaluate { project ->\n        if (project.hasProperty(\"android\")) {\n            android {\n                // Force application of main project's SDK version\n                compileSdkVersion(" + compileSdkVersion + ")\n            }\n        }\n    }"

	// 将afterEvaluate配置添加到allprojects块的结束括号之前
	// 确保在结束括号前添加换行符，保持格式正确
	newContent := content[:endIndex] + afterEvaluateConfig + "\n" + content[endIndex:]

	// Ensure file ends with newline
	if !strings.HasSuffix(newContent, "\n") {
		newContent += "\n"
	}

	return newContent, true
}
