package android_utils

import (
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strings"

	"pi/internal/common"
	"pi/internal/utils"
)

// findAllVersionsTomlFiles 查找目录下所有以 .versions.toml 结尾的文件（只遍历直接子目录）
func findAllVersionsTomlFiles(dirPath string) []string {
	var files []string

	// 读取目录内容
	dirEntries, err := os.ReadDir(dirPath)
	if err != nil {
		common.Log.Warningf("读取目录失败: %v\n", err)
		return files
	}

	// 遍历目录中的所有条目
	for _, entry := range dirEntries {
		// Handle文件
		if !entry.IsDir() {
			// Check文件名是否以 .versions.toml 结尾
			if strings.HasSuffix(entry.Name(), ".versions.toml") {
				files = append(files, filepath.Join(dirPath, entry.Name()))
			}
		} else {
			// Handle直接子目录
			subDirPath := filepath.Join(dirPath, entry.Name())
			subDirEntries, err := os.ReadDir(subDirPath)
			if err != nil {
				continue
			}
			// 遍历子目录中的文件
			for _, subEntry := range subDirEntries {
				if !subEntry.IsDir() && strings.HasSuffix(subEntry.Name(), ".versions.toml") {
					files = append(files, filepath.Join(subDirPath, subEntry.Name()))
				}
			}
		}
	}

	return files
}

// ExtractVersionWithDefaultPatterns 使用默认模式提取版本信息
// 可直接在测试中调用，包含完整的提取逻辑
func ExtractVersionWithDefaultPatterns(contentStr string) []string {
	// Create默认的compileSdkPatterns，用于第二次提取
	defaultCompileSdkPatterns := []string{
		// compileSdkVersion 31
		`(?i)compileSdkVersion\s+(\d+)`,
		// compileSdkVersion = 31
		`(?i)compileSdkVersion\s*=\s*(\d+)`,
		// compileSdkVersion = "31"
		`(?i)compileSdkVersion\s*=\s*["'](\d+)["']`,
		// compileSdkVersion(31)
		`(?i)compileSdkVersion\s*\(\s*(\d+)\s*\)`,
		// compileSdkVersion("31")
		`(?i)compileSdkVersion\s*\(\s*["'](\d+)["']\s*\)`,
		// compileSdk 31
		`(?i)compileSdk\s+(\d+)`,
		// compileSdk = 31
		`(?i)compileSdk\s*=\s*(\d+)`,
		// compileSdk = "31"
		`(?i)compileSdk\s*=\s*["'](\d+)["']`,
		// compileSdk(31)
		`(?i)compileSdk\s*\(\s*(\d+)\s*\)`,
		// compileSdk("31")
		`(?i)compileSdk\s*\(\s*["'](\d+)["']\s*\)`,
		// compileSdk { version = release(36) }
		`(?i)compileSdk\s*\{\s*version\s*=\s*\w+\(\s*(\d+)\s*\)\s*\}`,
		// compileSdk { version = "36" }
		`(?i)compileSdk\s*\{\s*version\s*=\s*["'](\d+)["']\s*\}`,
	}
	defaultBuildToolsPatterns := []string{
		`(?i)buildToolsVersion\s*=\s*["']([\d\.]+)(?:-[\w\.]+)?["']`,
		`buildToolsVersion\s*['"]([^'"]+)['"]|buildToolsVersion\s+([\d.]+)`,
	}
	// 提取插件版本
	pluginVersions := extractPluginVersionInner(contentStr,
		defaultCompileSdkPatterns, defaultBuildToolsPatterns)
	return pluginVersions
}

// ExtractPluginVersion 从appRoot目录下的gradle文件中提取Android Gradle Plugin版本和Kotlin版本
func ExtractPluginVersion(contentStr string, versions map[string]string) []string {

	// 使用默认模式提取版本信息
	pluginVersions := ExtractVersionWithDefaultPatterns(contentStr)

	common.Log.Infof(" - compileSdkVersion: %s, buildToolsVersion: %s\n", pluginVersions[0], pluginVersions[1])
	if pluginVersions[0] == "" {
		// Checkcom.mikepenz:version-catalog插件版本
		mikepenzVersions := extractMikepenzPluginVersion()
		common.Log.Infof("未找到AGP插件版本，检查com.mikepenz:version-catalog插件版本: %s\n", mikepenzVersions[0])
		if mikepenzVersions[0] != "" {
			// 如果找到插件版本且有对应关系，返回对应版本
			common.Log.Debugf("使用com.mikepenz:version-catalog插件对应的版本信息: CompileSdk=%s\n",
				mikepenzVersions[0])
			return mikepenzVersions
		}
	}

	if pluginVersions[0] == "" || pluginVersions[1] == "" {
		result := parseSdkByVar(contentStr, versions)
		if len(result) > 0 && result[0] != "" && pluginVersions[0] == "" {
			pluginVersions[0] = result[0]
		}
		if len(result) > 1 && result[1] != "" && pluginVersions[1] == "" {
			pluginVersions[1] = result[1]
		}
	}
	return pluginVersions
}

// extractMikepenzPluginVersion 从appRoot目录下的settings.gradle文件中提取com.mikepenz:version-catalog插件版本
// 并返回对应的依赖版本信息，格式与extractPluginVersionInner一致: [compileSdkVersion, buildToolsVersion]
func extractMikepenzPluginVersion() []string {
	if common.OutputProject.Android.AndroidExtra.MikepenzVersion == "0.12.0" {
		// 返回格式: [agpVersion, kotlinVersion, compileSdkVersion, buildToolsVersion]
		return []string{"36", ""}
	} else {
		return []string{"", "", "", ""}
	}
}

// extractDynamicAGPVersion 提取动态命名的AGP版本引用
// 例如: android-library = { id = "com.android.library", version.ref = "android-gradle" }
//
//	android-gradle = "8.13.0"
//
// 返回: AGP版本号
func extractDynamicAGPVersion(contentStr string) string {
	// 匹配动态命名模式:
	// 1. id = "com.android.application" 或 id = "com.android.library"
	// 2. module = "com.android.tools.build:gradle"
	dynamicRefPattern := regexp.MustCompile(`(?i)([\w-]+)\s*=\s*\{\s*(?:id\s*=\s*['"]com\.android\.(?:application|library)['"]|module\s*=\s*['"]com\.android\.tools\.build:gradle['"])\s*,\s*version\.ref\s*=\s*['"]([\w-]+)['"]\s*\}`)
	if matches := dynamicRefPattern.FindStringSubmatch(contentStr); len(matches) >= 3 {
		refName := matches[2] // 引用的变量名，如 "android-gradle"
		// 查找对应的版本定义: refName = "version"
		versionPattern := regexp.MustCompile(`(?i)` + regexp.QuoteMeta(refName) + `\s*=\s*['"]([\d\.]+)(?:-[\w\.]+)?['"]`)
		if versionMatches := versionPattern.FindStringSubmatch(contentStr); len(versionMatches) >= 2 {
			version := versionMatches[1]
			return version
		}
	}
	return ""
}

func extractPluginVersionInner(contentStr string,
	compileSdkPatterns, buildToolsPatterns []string) []string {

	pluginVersions := []string{"", ""} // [compileSdkVersion, buildToolsVersion]

	if pluginVersions[0] == "" && compileSdkPatterns != nil {
		for _, pattern := range compileSdkPatterns {
			re := regexp.MustCompile(pattern)
			matches := re.FindStringSubmatch(contentStr)
			if len(matches) >= 2 {
				pluginVersions[0] = matches[1] // 版本号在第二个分组
				break
			}
		}
	}
	if pluginVersions[1] == "" && buildToolsPatterns != nil {
		for _, pattern := range buildToolsPatterns {
			re := regexp.MustCompile(pattern)
			matches := re.FindStringSubmatch(contentStr)
			if len(matches) >= 2 {
				pluginVersions[1] = matches[1]
				break
			}
		}
	}

	common.Log.Debugf("插件版本检测结果  compileSdkVersion: %s, buildToolsVersion: %s\n", pluginVersions[0], pluginVersions[1])
	return pluginVersions
}

func ExtractJavaVersionFromTome(gradleFile string, javaPatterns []string) string {
	// Check文件是否存在
	if _, err := os.Stat(gradleFile); err != nil {
		return ""
	}

	// 读取文件内容
	content, err := os.ReadFile(gradleFile)
	if err != nil {
		return ""
	}

	contentStr := string(content)
	for _, pattern := range javaPatterns {
		re := regexp.MustCompile(pattern)
		matches := re.FindStringSubmatch(contentStr)
		if len(matches) >= 2 {
			javaVersion := matches[1]
			return javaVersion
		}
	}
	return ""
}

// parseVersionDefinitions 从文件中解析版本号定义
func parseVersionDefinitions(filePath string) map[string]string {
	content, err := os.ReadFile(filePath)
	if err != nil {
		return nil
	}

	contentStr := string(content)
	versions := make(map[string]string)

	// 匹配 key = 'value' 或 key = "value" 或 key = value 格式
	versionPattern := regexp.MustCompile(`(\w+)\s*=\s*['"]?([^'"\s]+)['"]?`)
	matches := versionPattern.FindAllStringSubmatch(contentStr, -1)
	for _, match := range matches {
		if len(match) > 2 {
			key := match[1]
			value := match[2]
			versions[key] = value
		}
	}

	return versions
}

func parseSdkByVar(content string, allVersions map[string]string) []string {
	keys := []string{common.KeyCompileSdk, common.KeyBuildToolsVersion, common.KeyCompileVersion}
	values := parseExtReferences(content, allVersions, keys)
	if values[0] == "" && values[2] != "" {
		values[0] = values[2]
	}
	if values[0] == "" {
		values = getRealValueFromGradleP(allVersions, content, keys)
	}
	return values
}

func getRealValueFromGradleP(extMap map[string]string, contentStr string, targetKeys []string) []string {
	if extMap == nil {
		return make([]string, len(targetKeys))
	}
	results := make([]string, len(targetKeys))

	for i, targetKey := range targetKeys {
		// 匹配 targetKey rootProject.xxx 格式
		valuePattern := regexp.MustCompile(fmt.Sprintf(`%s\s+rootProject\.(\w+)`, targetKey))
		match := valuePattern.FindStringSubmatch(contentStr)

		if len(match) > 1 {
			rootProjectKey := match[1]

			// 从 extMap 中查找对应的值
			if value, ok := extMap[rootProjectKey]; ok {
				results[i] = value
			} else {
				results[i] = ""
			}
		}
	}

	return results
}

func ParseGradleImport(rootDir string) ([]string, map[string]string) {
	path := ""
	if path = getGradleOrKts(rootDir); path == "" {
		return nil, nil
	}
	return parseBuildGradle(path)
}

func ExtractVersionDirect(rootDir string, versions map[string]string) {
	path := ""
	if path = getGradleOrKts(rootDir); path == "" {
		return
	}
	parseGradleVersions(path, versions)
}

func getGradleOrKts(rootDir string) string {
	buildGradlePath := filepath.Join(rootDir, "build.gradle")
	if _, err := os.Stat(buildGradlePath); err == nil {
		return buildGradlePath
	}
	buildGradlePath = filepath.Join(rootDir, "build.gradle.kts")
	if _, err := os.Stat(buildGradlePath); err == nil {
		return buildGradlePath
	}
	return ""
}

// parseBuildGradle 解析 build.gradle 文件，记录加载的其他文件路径
func parseBuildGradle(filePath string) ([]string, map[string]string) {
	content, err := os.ReadFile(filePath)
	if err != nil {
		return nil, nil
	}

	contentStr := string(content)
	loadedFiles := []string{}
	allVersions := make(map[string]string)

	// 匹配 apply from 语句（仅支持 file('...') 格式）
	applyFromPattern := regexp.MustCompile(`apply\s+from:\s*file\(['"](.*?)['"]\)`)
	matches := applyFromPattern.FindAllStringSubmatch(contentStr, -1)
	for _, match := range matches {
		if len(match) > 1 {
			loadedFile := match[1]
			// 计算绝对路径
			absPath := loadedFile
			if !filepath.IsAbs(loadedFile) {
				dir := filepath.Dir(filePath)
				absPath = filepath.Join(dir, loadedFile)
			}
			loadedFiles = append(loadedFiles, absPath)
		}
	}

	// 读取所有加载的文件，提取版本号定义
	for _, file := range loadedFiles {
		if _, err := os.Stat(file); err == nil {
			versions := parseVersionDefinitions(file)
			for k, v := range versions {
				allVersions[k] = v
			}
		}
	}

	return loadedFiles, allVersions
}

// parseGradleVersions 解析 build.gradle 或 build.gradle.kts 文件中的版本信息
func parseGradleVersions(filePath string, versions map[string]string) {
	content, err := os.ReadFile(filePath)
	if err != nil {
		return
	}

	contentStr := string(content)

	// 匹配 val key by extra(value) 格式
	// 支持字符串值：val objectboxVersion by extra("5.1.0")
	// 支持数字值：val _compileSdkVersion by extra(35)
	// 支持行尾注释：val _compileSdkVersion by extra(35) /* Android 15 */
	extraPattern := regexp.MustCompile(`val\s+([a-zA-Z0-9_]+)\s+by\s+extra\((?:["']([^"']+)['"]|([0-9]+))\)`)
	matches := extraPattern.FindAllStringSubmatch(contentStr, -1)

	for _, match := range matches {
		if len(match) >= 4 {
			key := match[1]
			var value string

			// Check是否匹配字符串值 (match[2]) 或数字值 (match[3])
			if match[2] != "" {
				value = match[2]
			} else if match[3] != "" {
				value = match[3]
			} else {
				continue
			}

			versions[key] = value
		}
	}
}

func parseClasspathDependencies(buildGradlePath string,
	versions map[string]string, targetDependencies []string) []string {
	result := make([]string, len(targetDependencies))
	// 读取 build.gradle 内容，解析 classpath 依赖
	content, err := os.ReadFile(buildGradlePath)
	if err != nil {
		return result
	}

	contentStr := string(content)

	// 匹配 classpath 依赖（支持带括号和不带括号的格式）
	classpathPattern := regexp.MustCompile(`classpath\s*\(?(\s*['"](.*?)['"]\s*)\)?`)
	matches := classpathPattern.FindAllStringSubmatch(contentStr, -1)
	dependencyToVersion := make(map[string]string)
	for _, match := range matches {
		if len(match) > 2 {
			dependency := match[2]

			// Check是否是目标依赖
			if len(targetDependencies) > 0 {
				isTarget := false
				for _, target := range targetDependencies {
					if strings.Contains(dependency, target) {
						isTarget = true
						break
					}
				}
				if !isTarget {
					continue
				}
			}

			// Check是否包含变量（支持 ${variable} 和 $variable 两种格式）
			varPattern := regexp.MustCompile(`\$\{?(\w+)\}?`)
			varMatches := varPattern.FindAllStringSubmatch(dependency, -1)
			if len(varMatches) > 0 {
				for _, varMatch := range varMatches {
					if len(varMatch) > 1 {
						varName := varMatch[1]
						if version, ok := versions[varName]; ok {
							// 记录这个依赖的版本
							dependencyToVersion[dependency] = version
						}
					}
				}
			}
		}
	}

	// 按照 targetDependencies 的顺序填充结果
	for i, target := range targetDependencies {
		for dependency, version := range dependencyToVersion {
			if strings.Contains(dependency, target) {
				result[i] = version
				break
			}
		}
	}
	if result[0] == "" {
		extractAGPVersionByVar(contentStr, versions)
		if versions[common.KeyAGPVersion] != "" {
			result[0] = versions[common.KeyAGPVersion]
		}
	}
	return result
}

// parseExtReferences 解析 ext 参数引用
func parseExtReferences(contentStr string,
	versions map[string]string, targetParams []string) []string {
	result := make([]string, len(targetParams))

	// 匹配 compileSdk ext.compileSdk 这样的行
	extAssignmentPattern := regexp.MustCompile(`\s*(\w+)\s+ext\.(\w+)`)
	matches := extAssignmentPattern.FindAllStringSubmatch(contentStr, -1)

	if len(matches) == 0 {
		// compileSdk project.properties.compileSdkVersion.toInteger()
		extAssignmentPattern = regexp.MustCompile(`\s*(\w+)\s+project\.properties\.(\w+)(?:\.toInteger\(\))?`)
		matches = extAssignmentPattern.FindAllStringSubmatch(contentStr, -1)
	}

	if len(matches) == 0 {
		// compileSdk = rootProject.extra["compileSdkVersion"] as Int
		extAssignmentPattern = regexp.MustCompile(`\s*(\w+)\s*=\s*rootProject\.extra\[["'](\w+)["']\](?:\s+as\s+\w+)?`)
		matches = extAssignmentPattern.FindAllStringSubmatch(contentStr, -1)
	}
	if len(matches) == 0 {
		// compileSdkVersion _compileSdkVersion 直接变量引用（只匹配targetParams中指定的左侧参数）
		if len(targetParams) > 0 {
			// 构建正则表达式，只匹配targetParams中指定的参数名
			escapedParams := make([]string, len(targetParams))
			for i, param := range targetParams {
				escapedParams[i] = regexp.QuoteMeta(param)
			}
			paramsPattern := strings.Join(escapedParams, "|")

			// 优先尝试匹配 compileSdk = _compileSdkVersion 格式（最常见）
			extAssignmentPattern = regexp.MustCompile(`\s*(` + paramsPattern + `)\s*=\s*(_?\w+)`)
			matches = extAssignmentPattern.FindAllStringSubmatch(contentStr, -1)

			// 如果没有匹配到，尝试匹配 compileSdk _compileSdkVersion 格式
			if len(matches) == 0 {
				extAssignmentPattern = regexp.MustCompile(`\s*(` + paramsPattern + `)\s+(_?\w+)`)
				matches = extAssignmentPattern.FindAllStringSubmatch(contentStr, -1)
			}
		}
	}
	// 按照 targetParams 的顺序填充结果
	for i, target := range targetParams {
		for _, match := range matches {
			if len(match) > 2 {
				leftParam := match[1]     // 左边的参数名，如 compileSdk
				rightExtParam := match[2] // 右边的参数名，如 compileSdk 或 _compileSdkVersion
				if leftParam == target {
					if version, ok := versions[rightExtParam]; ok {
						result[i] = version
					}
					break
				}
			}
		}
	}

	return result
}

func ParseExtBlock(rootDir string) map[string]string {
	buildGradlePath := filepath.Join(rootDir, "build.gradle")
	if _, err := os.Stat(buildGradlePath); err != nil {
		buildGradlePath = filepath.Join(rootDir, "build.gradle.kts")
	}
	if _, err := os.Stat(buildGradlePath); err != nil {
		return nil
	}
	return parseExtBlockInner(buildGradlePath)
}

func ParseGradleProterties(rootDir string) map[string]string {
	path := filepath.Join(rootDir, "gradle.properties")
	if _, err := os.Stat(path); err != nil {
		common.Log.Debugf("[日志] 文件 %s 不存在\n", path)
		return nil
	}

	common.Log.Debugf("[日志] 开始从文件 %s 提取属性\n", path)

	// 使用common包中定义的键值对匹配正则表达式
	keyValueRegex := common.RegexKeyValuePair

	// 使用新方法提取所有键值对
	results, err := utils.ExtractAllKeyValuePairs(path, keyValueRegex)
	if err != nil {
		common.Log.Debugf("[日志] 提取属性失败: %v\n", err)
		return nil
	}

	// 打印提取的属性
	for key, value := range results {
		common.Log.Debugf("[日志] 提取的属性: %s = %s\n", key, value)
	}

	common.Log.Debugf("[日志] 属性提取完成，共提取 %d 个属性\n", len(results))
	return results
}

func ParseTomlVersions(filePath string) map[string]string {
	content, err := os.ReadFile(filePath)
	if err != nil {
		return nil
	}

	contentStr := string(content)
	result := make(map[string]string)

	// 匹配 [versions] 部分
	versionsSectionPattern := regexp.MustCompile(`(?s)\[versions\](.*?)\n\[`)
	versionsSectionMatches := versionsSectionPattern.FindStringSubmatch(contentStr)

	var versionsContent string
	if len(versionsSectionMatches) >= 2 {
		versionsContent = versionsSectionMatches[1]
	} else {
		// 如果没有找到下一个 [ 部分，匹配到文件末尾
		versionsSectionPattern2 := regexp.MustCompile(`(?s)\[versions\](.*)`)
		versionsSectionMatches2 := versionsSectionPattern2.FindStringSubmatch(contentStr)
		if len(versionsSectionMatches2) >= 2 {
			versionsContent = versionsSectionMatches2[1]
		} else {
			return nil
		}
	}

	// 匹配 key = "value" 格式，支持单引号和双引号
	versionPattern := regexp.MustCompile(`^([a-zA-Z0-9_-]+)\s*=\s*["']([^"']+)["']`)
	lines := regexp.MustCompile(`\n`).Split(versionsContent, -1)

	for _, line := range lines {
		line = regexp.MustCompile(`^\s+`).ReplaceAllString(line, "") // 去除行首空格
		line = regexp.MustCompile(`\s+$`).ReplaceAllString(line, "") // 去除行尾空格

		// Skip空行和注释行
		if line == "" || regexp.MustCompile(`^\s*#`).MatchString(line) {
			continue
		}

		matches := versionPattern.FindStringSubmatch(line)
		if len(matches) >= 3 {
			key := matches[1]
			value := matches[2]
			result[key] = value
		}
	}
	extractAGPVersionByVar(contentStr, result)
	common.Log.Infof("agpVersion: %s \n", result[common.KeyAGPVersion])
	return result
}

func extractAGPVersionByVar(content string, result map[string]string) {

	// 1. 直接搜索com.android.tools.build:gradle:版本号格式，支持classpath '前缀
	gradlePluginPattern := regexp.MustCompile(`(?:classpath\s*['"])?com\.android\.tools\.build:gradle:([0-9]+\.[0-9]+\.[0-9]+)[^'"]*['"]?`)
	gradlePluginMatches := gradlePluginPattern.FindStringSubmatch(content)
	if len(gradlePluginMatches) >= 2 {
		agpVersion := gradlePluginMatches[1]
		result[common.KeyAGPVersion] = agpVersion
		return
	}

	// 2. 搜索Kotlin DSL格式的classpath("com.android.tools.build", "gradle", "7.3.0")
	gradlePluginKotlinPattern := regexp.MustCompile(`classpath\s*\(\s*["']com\.android\.tools\.build["']\s*,\s*["']gradle["']\s*,\s*["']([0-9]+\.[0-9]+\.[0-9]+)["']\s*\)`)
	gradlePluginKotlinMatches := gradlePluginKotlinPattern.FindStringSubmatch(content)
	if len(gradlePluginKotlinMatches) >= 2 {
		agpVersion := gradlePluginKotlinMatches[1]
		result[common.KeyAGPVersion] = agpVersion
		return
	}

	// 3. 直接搜索com.android.application:版本号格式，支持classpath '前缀
	androidAppPattern := regexp.MustCompile(`(?:classpath\s*['"])?com\.android\.application:([0-9]+\.[0-9]+\.[0-9]+)[^'"]*['"]?`)
	androidAppMatches := androidAppPattern.FindStringSubmatch(content)
	if len(androidAppMatches) >= 2 {
		agpVersion := androidAppMatches[1]
		result[common.KeyAGPVersion] = agpVersion
		return
	}

	// 4. 搜索Kotlin DSL格式的classpath("com.android.application", "版本号")
	androidAppKotlinPattern := regexp.MustCompile(`classpath\s*\(\s*["']com\.android\.application["']\s*,\s*["']([0-9]+\.[0-9]+\.[0-9]+)["']\s*\)`)
	androidAppKotlinMatches := androidAppKotlinPattern.FindStringSubmatch(content)
	if len(androidAppKotlinMatches) >= 2 {
		agpVersion := androidAppKotlinMatches[1]
		result[common.KeyAGPVersion] = agpVersion
		return
	}

	// 3. 搜索com.android.tools.build:gradle的version.ref引用
	gradlePluginRefPattern := regexp.MustCompile(`com\.android\.tools\.build:gradle.*?version\.ref\s*=\s*["']([^"]+)['"]`)
	gradlePluginRefMatches := gradlePluginRefPattern.FindStringSubmatch(content)
	if len(gradlePluginRefMatches) >= 2 {
		refKey := gradlePluginRefMatches[1]
		if version, exists := result[refKey]; exists {
			result[common.KeyAGPVersion] = version
			return
		}
	}

	// 4. 搜索com.android.application的version.ref引用
	androidAppRefPattern := regexp.MustCompile(`com\.android\.application.*?version\.ref\s*=\s*["']([^"]+)['"]`)
	androidAppRefMatches := androidAppRefPattern.FindStringSubmatch(content)
	if len(androidAppRefMatches) >= 2 {
		refKey := androidAppRefMatches[1]
		if version, exists := result[refKey]; exists {
			result[common.KeyAGPVersion] = version
			return
		}
	}
}

func ParseProjectVersions(rootDir string) ([]string, map[string]string) {
	_, versions := ParseGradleImport(rootDir)
	if versions == nil {
		versions = make(map[string]string)
	}
	ExtractVersionDirect(rootDir, versions)
	result := ParseExtBlock(rootDir)
	properties := ParseGradleProterties(rootDir)
	// D:\git_project\android_p\android-showcase\gradle\libs.versions.toml
	tomlVersions := ParseAllTomlVersions(filepath.Join(rootDir,
		"gradle"))
	// common.Log.Errorf("tomVersions: %v \n", tomlVersions)

	for k, v := range result {
		versions[k] = v
	}
	for k, v := range tomlVersions {
		versions[k] = v
	}
	for k, v := range properties {
		versions[k] = v
	}
	if _, ok := versions["java"]; ok {
		common.OutputProject.Android.JavaVersion = versions["java"]
	}
	if _, ok := versions["jvmTarget"]; ok {
		common.OutputProject.Android.JavaVersion = versions["jvmTarget"]
	}
	if _, ok := versions[common.KeyAGPVersion]; ok {
		common.OutputProject.Android.AGPVersion = versions[common.KeyAGPVersion]
	}

	return nil, versions
}

func ParseAllTomlVersions(dirPath string) map[string]string {
	result := make(map[string]string)

	// 遍历目录
	_ = filepath.Walk(dirPath, func(path string, info os.FileInfo, err error) error {
		if err != nil {
			return nil
		}

		// 只处理文件
		if !info.IsDir() {
			// Check文件名是否以 versions.toml 结尾
			if strings.HasSuffix(info.Name(), "versions.toml") {
				versions := ParseTomlVersions(path)
				// 合并结果
				for k, v := range versions {
					result[k] = v
				}
			}
		}

		return nil
	})

	return result
}
func parseExtBlockInner(filePath string) map[string]string {
	content, err := os.ReadFile(filePath)
	if err != nil {
		fmt.Printf("读取文件失败: %v\n", err)
		return nil
	}

	contentStr := string(content)
	result := make(map[string]string)

	// 匹配 set("key", value) 格式，其中 value 是数字或字符串字面量
	setPattern := regexp.MustCompile(`set\(["']([^"']+)["'],\s*(\d+|"[^"]*"|'[^']*')\s*\)`)
	matches := setPattern.FindAllStringSubmatch(contentStr, -1)

	for _, match := range matches {
		if len(match) > 2 {
			key := match[1]
			value := match[2]
			// 清理引号
			value = regexp.MustCompile(`^["']|["']$`).ReplaceAllString(value, "")
			// 只保留版本号相关的键值对
			result[key] = value
		}
	}

	// 匹配 key = value 格式，支持数字或带引号的字符串
	keyValuePattern := regexp.MustCompile(`([a-zA-Z0-9_]+)\s*=\s*(\d+|"[^"]*"|'[^']*')`)
	matches = keyValuePattern.FindAllStringSubmatch(contentStr, -1)

	for _, match := range matches {
		if len(match) > 2 {
			key := match[1]
			value := match[2]
			// 清理引号
			value = regexp.MustCompile(`^["']|["']$`).ReplaceAllString(value, "")
			// 只保留版本号相关的键值对
			result[key] = value
		}
	}

	return result
}
