package flutter_utils

import (
	"fmt"
	"os"
	"path/filepath"
	"pi/internal/common"
	"pi/internal/utils"
	"regexp"
	"strings"
)

// ParseVersionConstraint 解析版本约束字符串，提取版本号
// 支持以下格式：
// - ">=3.24.0" -> "3.24.0"
// - ">=3.24.0 <4.0.0" -> "3.24.0"
// - "3.24.0" -> "3.24.0"
// - "^3.24.0" -> "3.24.0"
// - "~3.24.0" -> "3.24.0"
// - ">=3.24.0 <4.0.0" -> "3.24.0"
// - "<4.0.0" -> "4.0.0"
// - "<=4.0.0" -> "4.0.0"
// - ">3.24.0" -> "3.24.0"
// - "^3.24.0 <4.0.0" -> "3.24.0"
// - "~3.24.0 <4.0.0" -> "3.24.0"
// - ">3.24.0 <4.0.0" -> "3.24.0"
// 返回解析后的版本号，如果解析失败则返回空字符串
func ParseVersionConstraint(version string) string {
	if version == "" {
		return ""
	}

	// 去除首尾空格和引号
	version = strings.TrimSpace(version)
	version = strings.Trim(version, "\"'")

	// Handle caret (^) 约束
	if after, ok := strings.CutPrefix(version, "^"); ok {
		version = after
	}

	// Handle tilde (~) 约束
	if after, ok := strings.CutPrefix(version, "~"); ok {
		version = after
	}

	// Check是否有范围约束（包含空格，如 "3.24.0 <4.0.0"）
	if strings.Contains(version, " ") {
		// 提取第一个版本号
		parts := strings.Fields(version)
		if len(parts) > 0 {
			// 第一个部分可能是版本号或带约束的版本号
			firstPart := parts[0]
			// 如果第一个部分包含操作符，提取版本号
			if strings.Contains(firstPart, ">=") {
				firstPart = strings.TrimSpace(strings.Split(firstPart, ">=")[1])
			} else if strings.Contains(firstPart, ">") {
				firstPart = strings.TrimSpace(strings.Split(firstPart, ">")[1])
			} else if strings.Contains(firstPart, "<=") {
				firstPart = strings.TrimSpace(strings.Split(firstPart, "<=")[1])
			} else if strings.Contains(firstPart, "<") {
				firstPart = strings.TrimSpace(strings.Split(firstPart, "<")[1])
			}
			version = firstPart
		}
	} else {
		// Handle >= 约束
		if strings.Contains(version, ">=") {
			version = strings.TrimSpace(strings.Split(version, ">=")[1])
		}

		// Handle > 约束（在>=之后处理，避免误判）
		if strings.Contains(version, ">") && !strings.Contains(version, ">=") {
			version = strings.TrimSpace(strings.Split(version, ">")[1])
		}

		// Handle <= 约束
		if strings.Contains(version, "<=") {
			version = strings.TrimSpace(strings.Split(version, "<=")[1])
		}

		// Handle < 约束（在<=之后处理，避免误判）
		if strings.Contains(version, "<") && !strings.Contains(version, "<=") {
			version = strings.TrimSpace(strings.Split(version, "<")[1])
		}
	}

	// 去除可能的引号
	version = strings.Trim(version, "\"'")

	return version
}

// IsFlutterLibProject 检测Flutter项目是否是lib项目
// 检测标准：没有android和ios目录
func IsFlutterLibProject(projectPath string) bool {
	// Checkandroid目录是否存在
	androidDir := filepath.Join(projectPath, "android")
	if _, err := os.Stat(androidDir); !os.IsNotExist(err) {
		// 存在android目录，不是lib项目
		return false
	}

	// Checkios目录是否存在
	iosDir := filepath.Join(projectPath, "ios")
	if _, err := os.Stat(iosDir); !os.IsNotExist(err) {
		// 存在ios目录，不是lib项目
		return false
	}

	// 没有android和ios目录，但存在pubspec.yaml文件，是lib项目
	return true
}

// IsFlutterProject 判断是否为Flutter项目
// Check是否同时存在pubspec.yaml文件和lib目录
func IsFlutterProject(projectPath string) bool {
	pubspecPath := filepath.Join(projectPath, "pubspec.yaml")
	if _, err := os.Stat(pubspecPath); err == nil {
		libDir := filepath.Join(projectPath, "lib")
		if _, err := os.Stat(libDir); err == nil {
			return true
		}
		packageDir := filepath.Join(projectPath, "packages")
		if _, err := os.Stat(packageDir); err == nil {
			return true
		}
		isMelosProject := IsMelosProject(projectPath)
		if isMelosProject {
			return true
		}
	}
	pubspecPath = filepath.Join(projectPath, "api", "pubspec.yaml")
	if _, err := os.Stat(pubspecPath); err == nil {
		return true
	}

	// Check子文件夹，查找包含pubspec.yaml和lib文件夹的子目录
	entries, err := os.ReadDir(projectPath)
	if err == nil {
		for _, entry := range entries {
			if entry.IsDir() {
				subDirPath := filepath.Join(projectPath, entry.Name())
				// Skipapi目录，已经检查过了
				if entry.Name() == "api" {
					continue
				}
				// Check子目录中是否同时存在pubspec.yaml和lib文件夹
				subPubspecPath := filepath.Join(subDirPath, "pubspec.yaml")
				subLibDir := filepath.Join(subDirPath, "lib")
				if _, err := os.Stat(subPubspecPath); err == nil {
					if _, err := os.Stat(subLibDir); err == nil {
						return true
					}
				}
			}
		}
	}

	return false
}

// DetectDartInfo 检测Flutter项目
func DetectDartInfo() (common.FlutterInfo, error) {
	info := common.FlutterInfo{
		ProjectPath: common.OutputProject.Flutter.Dir,
	}
	err := error(nil)
	contentStr := ""
	// 主工程不需要编译,使用子工程依赖版本
	if contentStr, err = getMainInfo(); err != nil {
		return info, err
	}
	info = getDartAndFlutterVersion(contentStr)
	if contentStr2, err2 := getExamInfo(); err2 == nil {
		info2 := getDartAndFlutterVersion(contentStr2)
		if CompareVersions(info2.DartVersion, info.DartVersion) > 0 {
			info.DartVersion = info2.DartVersion
		}
		if CompareVersions(info2.FlutterVersion, info.FlutterVersion) > 0 {
			info.FlutterVersion = info2.FlutterVersion
		}
	}
	if contentStr3, err2 := getLibInfo(); err2 == nil {
		info3 := getDartAndFlutterVersion(contentStr3)
		if CompareVersions(info3.DartVersion, info.DartVersion) > 0 {
			info.DartVersion = info3.DartVersion
		}
		if CompareVersions(info3.FlutterVersion, info.FlutterVersion) > 0 {
			info.FlutterVersion = info3.FlutterVersion
		}
	}

	// 提取flutter_lints和web相关依赖版本，并获取对应的dart版本
	updateDartVersionFromPackage(contentStr, common.PackageFlutterLints, &info)
	updateDartVersionFromPackage(contentStr, common.PackageWeb, &info)
	updateDartVersionFromPackage(contentStr, common.PackageSharedP, &info)

	return info, nil
}

func getMainInfo() (string, error) {
	pubspecPath := filepath.Join(common.OutputProject.Flutter.Dir, common.FlutterYamlFile)
	if _, err := os.Stat(pubspecPath); os.IsNotExist(err) {
		return "", fmt.Errorf("pubspec.yaml not exist")
	}
	content, err := os.ReadFile(pubspecPath)
	if err != nil {
		return "", err
	}
	return string(content), nil
}

func getExamInfo() (string, error) {
	pubspecPath := filepath.Join(common.OutputProject.Flutter.Dir, "example", common.FlutterYamlFile)
	if _, err := os.Stat(pubspecPath); os.IsNotExist(err) {
		return "", fmt.Errorf("pubspec.yaml not exist")
	}
	content, err := os.ReadFile(pubspecPath)
	if err != nil {
		return "", err
	}
	return string(content), nil
}

func getLibInfo() (string, error) {
	pubspecPath := filepath.Join(filepath.Dir(
		common.OutputProject.Flutter.Dir), common.FlutterYamlFile)
	if _, err := os.Stat(pubspecPath); os.IsNotExist(err) {
		return "", fmt.Errorf("pubspec.yaml not exist")
	}
	content, err := os.ReadFile(pubspecPath)
	if err != nil {
		return "", err
	}
	return string(content), nil
}

func getDartAndFlutterVersion(contentStr string) common.FlutterInfo {
	info := common.FlutterInfo{
		ProjectPath:    common.OutputProject.Flutter.Dir,
		DartVersion:    "3.16.0", // 默认版本
		FlutterVersion: "3.24.0", // 默认版本
	}
	if strings.Contains(contentStr, "environment:") {
		lines := strings.Split(contentStr, "\n")
		inEnvironmentBlock := false

		for _, line := range lines {
			trimmedLine := strings.TrimSpace(line)

			// 检测是否进入environment块
			if trimmedLine == "environment:" {
				inEnvironmentBlock = true
				continue
			}

			// 如果在environment块内，查找sdk行
			if inEnvironmentBlock && strings.HasPrefix(trimmedLine, "sdk:") {
				// 提取sdk版本号
				parts := strings.SplitN(trimmedLine, ":", 2)
				if len(parts) >= 2 {
					version := strings.Trim(strings.TrimSpace(parts[1]), "\"'")
					// 去除注释部分
					if commentIndex := strings.Index(version, "#"); commentIndex != -1 {
						version = strings.TrimSpace(version[:commentIndex])
					}
					version = strings.TrimSpace(version)
					if version != "" {
						// Handle版本号，获取最小和最大版本号
						minVersion := processVersionConstraint(version)
						// 保留原始版本信息用于显示
						info.DartVersion = minVersion
					}
				}
			}

			// 如果在environment块内，查找flutter行
			//   flutter: 3.41.2 # update `.fvmrc` config
			if inEnvironmentBlock && strings.HasPrefix(trimmedLine, "flutter:") {
				// 提取flutter版本号
				parts := strings.SplitN(trimmedLine, ":", 2)
				if len(parts) >= 2 {
					// 去除前后空格和引号
					versionPart := strings.Trim(strings.TrimSpace(parts[1]), "\"'")
					// 去除空格后的部分（包括注释）
					if spaceIndex := strings.Index(versionPart, " "); spaceIndex != -1 {
						versionPart = versionPart[:spaceIndex]
					}
					// 去除注释部分
					if commentIndex := strings.Index(versionPart, "#"); commentIndex != -1 {
						versionPart = versionPart[:commentIndex]
					}
					// 再次去除前后空格，确保版本号干净
					versionPart = strings.TrimSpace(versionPart)
					if versionPart != "" {
						// Handle版本号，获取最小和最大版本号
						minVersion := processVersionConstraint(versionPart)
						// 保留原始版本信息用于显示
						info.FlutterVersion = minVersion
					}
				}
			}

			// 如果遇到非缩进行，认为environment块结束
			if inEnvironmentBlock && trimmedLine != "" && !strings.HasPrefix(line, " ") && !strings.HasPrefix(line, "\t") {
				break
			}
		}
	}
	return info
}

// getDartVersionFromPackage 根据包名和版本获取对应的dart版本
func getDartVersionFromPackage(packageName, packageVersion string) string {
	// 将版本号转换成5位数字
	versionNum := utils.ConvertVersionToNumber(packageVersion)
	// 根据包名和版本号返回对应的dart版本
	switch packageName {
	case common.PackageFlutterLints:
		// flutter_lints包版本对应关系
		// 参考：https://github.com/flutter/packages/blob/main/packages/flutter_lints/CHANGELOG.md
		if versionNum >= 10000 && versionNum < 20000 {
			return "2.17.0"
		}
		if versionNum >= 20000 && versionNum < 30000 {
			return "2.17.0"
		}
		if versionNum >= 30000 && versionNum < 40000 {
			return "3.0.0"
		}
		if versionNum >= 40000 && versionNum < 50000 {
			return "3.3.0"
		}
		if versionNum >= 50000 && versionNum < 60000 {
			return "3.5.0"
		}
		if versionNum >= 60000 {
			return "3.8.0"
		}
		return ""
	case common.PackageWeb:
		// web包版本对应关系
		// 参考：https://pub.dev/packages/web/versions
		if versionNum >= 10000 {
			return "3.4.0"
		}
		if versionNum >= 0 {
			return "3.2.0"
		}
		return ""
	case common.PackageSharedP:
		// shared_preferences包版本对应关系
		// 参考：https://pub.dev/packages/shared_preferences/versions
		return GetSharedPV(versionNum)
	default:
		return ""
	}
}

func GetSharedPV(versionNum int) string {
	// 2.5.43 -> 3.9
	if versionNum >= 20504 {
		return "3.9.0"
	}
	// 2.3.5-2.3.4 -> 3.5
	if versionNum >= 20304 && versionNum < 20504 {
		return "3.5.0"
	}
	// 2.3.3-2.3.2 -> 3.4
	if versionNum >= 20302 && versionNum < 20304 {
		return "3.4.0"
	}
	// 2.3.1-2.3.0 -> 3.3
	if versionNum >= 20300 && versionNum < 20302 {
		return "3.3.0"
	}
	// 2.2.3 -> 3.1
	if versionNum == 20203 {
		return "3.1.0"
	}
	// 2.2.2-2.2.1 -> 2.19
	if versionNum >= 20201 && versionNum < 20203 {
		return "2.19.0"
	}
	// 2.2.0-2.1.2 -> 2.18
	if versionNum >= 20102 && versionNum <= 20200 {
		return "2.18.0"
	}
	// 2.1.1-2.0.20 -> 2.17
	if versionNum >= 20020 && versionNum <= 20101 {
		return "2.17.0"
	}
	// 2.0.18-2.0.7 -> 2.14
	if versionNum >= 20007 && versionNum <= 20018 {
		return "2.14.0"
	}
	// 2.0.6-2.0.0 -> 2.12
	if versionNum >= 20000 && versionNum <= 20006 {
		return "2.12.0"
	}
	// 0.5.x -> 2.1
	if versionNum >= 500 && versionNum < 600 {
		return "2.1.0"
	}
	// 0.4.x -> 2.0
	if versionNum >= 400 && versionNum < 500 {
		return "2.0.0"
	}
	// 0.3.x-0.1.x -> 1.8
	if versionNum >= 100 && versionNum < 400 {
		return "1.8.0"
	}
	return ""
}

// extractDartVersionFromPackage 从pubs		pec.yaml中提取指定包的版本，并返回对应的dart版本
func extractDartVersionFromPackage(contentStr, packageName string) string {
	lines := strings.Split(contentStr, "\n")
	inDependenciesBlock := false
	inDevDependenciesBlock := false

	for _, line := range lines {
		trimmedLine := strings.TrimSpace(line)

		// 检测是否进入dependencies块
		if trimmedLine == "dependencies:" {
			inDependenciesBlock = true
			inDevDependenciesBlock = false
			continue
		}

		// 检测是否进入dev_dependencies块
		if trimmedLine == "dev_dependencies:" {
			inDevDependenciesBlock = true
			inDependenciesBlock = false
			continue
		}

		// Check是否有指定的包
		if inDependenciesBlock || inDevDependenciesBlock {
			if strings.HasPrefix(trimmedLine, packageName+":") {
				// 提取包版本号
				parts := strings.SplitN(trimmedLine, ":", 2)
				if len(parts) >= 2 {
					version := strings.Trim(strings.TrimSpace(parts[1]), "\"'")
					if version != "" {
						// 移除^前缀
						version = strings.TrimPrefix(version, "^")
						// 获取对应的dart版本
						return getDartVersionFromPackage(packageName, version)
					}
				}
			}
		}

		// 如果遇到非缩进行，认为块结束
		if (inDependenciesBlock || inDevDependenciesBlock) && trimmedLine != "" && !strings.HasPrefix(line, " ") && !strings.HasPrefix(line, "\t") {
			break
		}
	}

	return ""
}

// updateDartVersionFromPackage 从pubspec.yaml中提取指定包的版本，并更新DartInfo
func updateDartVersionFromPackage(contentStr, packageName string, info *common.FlutterInfo) {
	dartVersion := extractDartVersionFromPackage(contentStr, packageName)
	if dartVersion != "" {
		// 与原dart版本比较，取大值
		if CompareVersions(dartVersion, info.DartVersion) > 0 {
			// 更新dart版本显示
			info.DartVersion = dartVersion
		}
	}
}

func CompareVersions(v1, v2 string) int {
	v1Num := utils.ConvertVersionToNumber(v1)
	v2Num := utils.ConvertVersionToNumber(v2)
	if v1Num > v2Num {
		return 1
	} else if v1Num < v2Num {
		return -1
	}
	return 0
}

// processVersionConstraint 处理版本约束
// 对于固定版本号（如 "3.3.4"），返回最小版本号为3.3.4，最大版本号为4.0.0
// 对于范围版本号（如 ">=3.3.4 <4.0.0"），解析并返回最小和最大版本号
// 对于^前缀版本号（如 "^3.10.0"），等价于 ">=3.10.0 <4.0.0"
func processVersionConstraint(version string) (minVersion string) {
	// 默认值
	minVersion = ""

	// Check是否已经是范围版本号
	if strings.Contains(version, ">=") && strings.Contains(version, "<") {
		// Handle形如 ">=3.3.4 <4.0.0" 的范围版本号
		parts := strings.Fields(version)
		if len(parts) >= 2 {
			if strings.HasPrefix(parts[0], ">=") {
				minVersion = strings.TrimPrefix(parts[0], ">=")
			}
		}
	} else if strings.HasPrefix(version, ">=") {
		// 只有最小版本号
		minVersion = strings.TrimPrefix(version, ">=")
	} else if strings.HasPrefix(version, "^") {
		// Handle^前缀版本号，如^3.10.0
		// 去除^前缀
		minVersion = strings.TrimPrefix(version, "^")
	} else {
		// 固定版本号处理
		minVersion = version
	}

	return minVersion
}

// ExtractFlutterVersionFromLock 从pubspec.lock文件中提取Flutter版本
// 返回Flutter版本字符串，如果提取失败则返回空字符串
func ExtractFlutterVersionFromLock(projectPath string) string {
	pubspecLockPath := filepath.Join(projectPath, "pubspec.lock")
	if _, err := os.Stat(pubspecLockPath); os.IsNotExist(err) {
		return ""
	}

	content, err := os.ReadFile(pubspecLockPath)
	if err != nil {
		return ""
	}

	lines := strings.Split(string(content), "\n")
	inSdksSection := false
	var flutterVersion string
	var dartVersion string

	for _, line := range lines {
		trimmedLine := strings.TrimSpace(line)

		// 检测是否进入sdks块
		if trimmedLine == "sdks:" {
			inSdksSection = true
			continue
		}

		// 如果在sdks块内，查找flutter行
		if inSdksSection && strings.HasPrefix(trimmedLine, "flutter:") {
			// 提取flutter版本号
			parts := strings.SplitN(trimmedLine, ":", 2)
			if len(parts) >= 2 {
				version := strings.Trim(strings.TrimSpace(parts[1]), "\"'")
				if version != "" {
					flutterVersion = ParseVersionConstraint(version)
				}
			}
		}

		// 如果在sdks块内，查找dart行
		if inSdksSection && strings.HasPrefix(trimmedLine, "dart:") {
			// 提取dart版本号
			parts := strings.SplitN(trimmedLine, ":", 2)
			if len(parts) >= 2 {
				version := strings.Trim(strings.TrimSpace(parts[1]), "\"'")
				if version != "" {
					dartVersion = ParseVersionConstraint(version)
				}
			}
		}

		// 如果遇到非缩进行，认为sdks块结束
		if inSdksSection && trimmedLine != "" && !strings.HasPrefix(line, " ") && !strings.HasPrefix(line, "\t") {
			break
		}
	}

	// 简化版本号表示，只保留主要的Flutter版本部分
	// 例如：3.18.0-18.0.pre.54 -> 3.18.0
	if flutterVersion != "" {
		if idx := strings.Index(flutterVersion, "-"); idx != -1 {
			flutterVersion = flutterVersion[:idx]
		}
	}
	// 如果没有flutter版本，但有dart版本，则从dart版本推断flutter版本
	if dartVersion != "" {
		dartVersionNum := ConvertStringVersionToNumber(dartVersion)
		flutterVersionNum := GetFlutterVersionsByDartNumber(dartVersionNum)
		if flutterVersion != "" && ConvertStringVersionToNumber(flutterVersion) <
			flutterVersionNum {
			flutterVersion = NumToVersionString(flutterVersionNum)
		}
	}

	return flutterVersion
}

// ExtractGradleVersion 从Flutter项目的android目录中提取Gradle版本号
// 返回Gradle版本字符串，如果提取失败则返回空字符串
func ExtractGradleVersion(androidDir string) string {
	propertiesPath := filepath.Join(androidDir, "gradle", "wrapper", "gradle-wrapper.properties")

	if _, err := os.Stat(propertiesPath); os.IsNotExist(err) {
		return ""
	}

	content, err := os.ReadFile(propertiesPath)
	if err != nil {
		return ""
	}

	re := regexp.MustCompile(`gradle-([0-9.]+)-all\.zip`)
	matches := re.FindStringSubmatch(string(content))
	if len(matches) > 1 {
		return matches[1]
	}

	return ""
}
