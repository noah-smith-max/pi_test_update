package android_utils

import (
	"os"
	"path/filepath"
	"pi/internal/common"
	"regexp"
)

// ExtractPluginVersion 从appRoot目录下的gradle文件中提取Android Gradle Plugin版本和Kotlin版本
func ExtractAGPVersion(appRoot string, modules []string, versions map[string]string) string {
	gradleFiles := []string{
		// Check根目录下的gradle文件
		filepath.Join(appRoot, "versions.gradle"),
		filepath.Join(appRoot, "gradle", "libs.versions.toml"), // Check版本目录文件
	}

	// 查找上级目录gradle中所有以 .versions.toml 结尾的文件
	upperGradleDir := filepath.Join(appRoot, "gradle")
	if _, err := os.Stat(upperGradleDir); err == nil {
		upperGradleFiles := findAllVersionsTomlFiles(upperGradleDir)
		gradleFiles = append(gradleFiles, upperGradleFiles...)
	}

	// 匹配AGP版本声明的多种格式
	agpPatterns := []string{
		// Android Gradle Plugin版本声明的多种格式
		// versions.android_gradle_plugin = '7.4.0-rc03'
		`(?i)versions.android_gradle_plugin\s*=\s*["']([\d\.]+)(?:-[\w\.]+)?["']`,
		// libs.versions.toml格式: agp = "7.4.2"
		`(?i)agp\s*=\s*["']([\d\.]+)(?:-[\w\.]+)?["']`,
		`(?i)androidGradlePlugin\s*=\s*["']([\d\.]+)(?:-[\w\.]+)?["']`,
		`(?i)gradle\.plugin\.android\s*=\s*["']([\d\.]+)(?:-[\w\.]+)?["']`,
	}

	agpVersion := extractAGPVersionInner(gradleFiles, agpPatterns)
	if agpVersion != "" {
		return agpVersion
	}
	gradleFiles = []string{
		filepath.Join(appRoot, "build.gradle.kts"),
		filepath.Join(appRoot, "build.gradle"),
		filepath.Join(appRoot, "settings.gradle.kts"),
		filepath.Join(appRoot, "settings.gradle"),
	}

	// 匹配AGP版本声明的多种格式
	agpPatterns = []string{
		// ext.agpVersion = "8.5.0"
		`(?i)ext.agpVersion\s*=\s*["']([\d\.]+)(?:-[\w\.]+)?["']`,
		// Groovy DSL格式: classpath 'com.android.tools.build:gradle:7.4.2'
		`(?i)classpath\s*['"]com\.android\.tools\.build:gradle:([\d\.]+)['"]`,
		// Kotlin DSL格式: classpath("com.android.tools.build:gradle:7.4.2")
		`(?i)classpath\([\s]*['"]com\.android\.tools\.build:gradle:([\d\.]+)['"][\s]*\)`,
		// Groovy DSL plugins块格式: id 'com.android.application' version '7.4.2'
		`(?i)id\s*['"]com\.android\.application['"]\s*version\s*['"]([\d\.]+)['"]`,
		`(?i)id\s*['"]com\.android\.library['"]\s*version\s*['"]([\d\.]+)['"]`,
		// Kotlin DSL plugins块格式: id("com.android.application") version "7.4.2"
		`(?i)id\s*\(\s*['"]com\.android\.application['"]\s*\)\s*version\s*['"]([\d\.]+)['"]`,
		`(?i)id\s*\(\s*['"]com\.android\.library['"]\s*\)\s*version\s*['"]([\d\.]+)['"]`,
	}

	agpVersion = extractAGPVersionInner(gradleFiles, agpPatterns)
	if agpVersion != "" {
		return agpVersion
	}

	// 如果在根目录的gradle文件中没有找到AGP版本，尝试从modules下的gradle文件中提取
	if len(modules) > 0 {
		for _, module := range modules {
			moduleGradleFiles := []string{
				filepath.Join(appRoot, module, "build.gradle.kts"),
				filepath.Join(appRoot, module, "build.gradle"),
			}

			moduleAGPVersion := extractAGPVersionInner(moduleGradleFiles, agpPatterns)
			if moduleAGPVersion != "" {
				agpVersion = moduleAGPVersion
				return agpVersion
			}
		}
	}

	common.Log.Debugf("AGP版本检测结果 - AGP: %s\n", agpVersion)

	// Checkcom.mikepenz:version-catalog插件版本
	agpVersion = extractMikepenzAGPPluginVersion(appRoot)
	common.Log.Infof("未找到AGP插件版本，检查com.mikepenz:version-catalog插件版本: %s\n", agpVersion)
	if agpVersion != "" {
		// 如果找到插件版本且有对应关系，返回对应版本
		common.Log.Debugf("使用com.mikepenz:version-catalog插件对应的版本信息: AGP=%s\n",
			agpVersion)
		return agpVersion
	}

	// if len(versions) > 0 {
	if agpVersion == "" {
		agpVersion = parseGradleAgpVersion(appRoot, versions)
	}

	return agpVersion
}

func extractAGPVersionInner(gradleFiles, agpPatterns []string) string {
	agpVersion := ""

	// 依次检查每个文件
	for _, gradleFile := range gradleFiles {
		// Check文件是否存在
		if _, err := os.Stat(gradleFile); err != nil {
			continue
		}

		// 读取文件内容
		content, err := os.ReadFile(gradleFile)
		if err != nil {
			continue
		}

		contentStr := string(content)

		if agpVersion == "" {
			for _, pattern := range agpPatterns {
				re := regexp.MustCompile(pattern)
				matches := re.FindStringSubmatch(contentStr)
				if len(matches) >= 2 {
					agpVersion = matches[1] // 版本号在第二个分组
					common.Log.Debugf("从%s中找到AGP版本: %s\n", gradleFile, agpVersion)
					break
				}
			}
		}

		if agpVersion == "" {
			agpVersion = extractDynamicAGPVersion(contentStr)
		}

		if agpVersion != "" {
			break
		}

	}

	common.Log.Debugf("AGP版本检测结果 - AGP: %s\n", agpVersion)
	return agpVersion
}

func extractMikepenzAGPPluginVersion(appRoot string) string {
	// Checksettings.gradle文件
	settingsFiles := []string{
		filepath.Join(appRoot, "settings.gradle.kts"),
		filepath.Join(appRoot, "settings.gradle"),
	}

	// 匹配com.mikepenz:version-catalog插件版本声明的格式
	mikepenzPatterns := []string{
		// 匹配com.mikepenz:version-catalog插件版本声明的格式
		`(?i)com\.mikepenz:version-catalog:([\d\.]+)(?:-[\w\.]+)?`,
	}

	// 依次检查每个文件
	for _, settingsFile := range settingsFiles {
		// Check文件是否存在
		if _, err := os.Stat(settingsFile); err != nil {
			continue
		}

		// 读取文件内容
		content, err := os.ReadFile(settingsFile)
		if err != nil {
			continue
		}

		contentStr := string(content)

		// 查找mikepenz插件版本
		for _, pattern := range mikepenzPatterns {
			re := regexp.MustCompile(pattern)
			matches := re.FindStringSubmatch(contentStr)
			if len(matches) >= 2 {
				version := matches[1] // 版本号在第二个分组
				common.Log.Debugf("从%s中找到com.mikepenz:version-catalog插件版本: %s\n", settingsFile, version)
				common.OutputProject.Android.AndroidExtra.MikepenzVersion = version
				// 固定的对应关系表
				if version == "0.12.0" {
					// 返回格式: [agpVersion, kotlinVersion, compileSdkVersion, buildToolsVersion]
					return "9.0.0-rc03"
				}
				// 没有对应关系时返回空值
				return ""
			}
		}
	}

	// 没有找到插件版本
	common.Log.Debugf("在%s目录下的settings.gradle文件中未找到com.mikepenz:version-catalog插件\n", appRoot)
	return ""
}

func parseGradleAgpVersion(rootDir string, allVersions map[string]string) string {
	buildGradlePath := filepath.Join(rootDir, "build.gradle")
	if _, err := os.Stat(buildGradlePath); err != nil {
		buildGradlePath = filepath.Join(rootDir, "build.gradle.kts")
		if _, err := os.Stat(buildGradlePath); err != nil {
			return ""
		}
	}
	return parseClasspathDependencies(buildGradlePath, allVersions,
		[]string{"com.android.tools.build:gradle"})[0]
}
