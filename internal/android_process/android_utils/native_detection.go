package android_utils

import (
	"os"
	"path/filepath"
	"pi/internal/common"
	"pi/internal/utils"
	"regexp"
	"strconv"
	"strings"
)

// HasNativeSourceFiles 检查指定目录及其子目录中是否包含C/C++源文件
// dirPath: 要检查的目录路径
// 返回: true表示包含C/C++源文件，false表示不包含
func HasNativeSourceFiles(dirPath string) bool {
	// 定义C/C++文件扩展名列表
	nativeExtensions := map[string]bool{
		".c":     true,
		".cpp":   true,
		".cc":    true,
		".cxx":   true,
		".h":     true,
		".hpp":   true,
		".hh":    true,
		".hxx":   true,
		".m":     true, // Objective-C
		".mm":    true, // Objective-C++
		".swift": true, // Swift
	}

	// 用于在找到第一个native文件时提前终止
	found := false

	// 遍历目录及其子目录
	_ = filepath.Walk(dirPath, func(path string, info os.FileInfo, err error) error {
		if err != nil {
			// Skip无法访问的文件或目录
			return filepath.SkipDir
		}

		// 如果已经找到native文件，提前返回
		if found {
			return filepath.SkipAll
		}

		// 只检查普通文件
		if !info.IsDir() {
			ext := strings.ToLower(filepath.Ext(path))
			if nativeExtensions[ext] {
				// Check是否在标准的native代码目录中，减少误判
				relPath, err := filepath.Rel(dirPath, path)
				if err == nil {
					parts := strings.Split(relPath, string(filepath.Separator))
					for _, part := range parts {
						if strings.Contains(strings.ToLower(part), "cpp") ||
							strings.Contains(strings.ToLower(part), "native") ||
							strings.Contains(strings.ToLower(part), "jni") ||
							strings.Contains(strings.ToLower(part), "c++") {
							found = true
							return filepath.SkipAll
						}
					}

					// 对于直接在src/main/cpp或类似目录下的文件，也认为是native代码
					srcMainParts := []string{"src", "main", "cpp"}
					pathParts := strings.Split(strings.ToLower(relPath), string(filepath.Separator))

					if len(pathParts) >= len(srcMainParts) {
						matchCount := 0
						for i, part := range srcMainParts {
							if i < len(pathParts) && pathParts[i] == part {
								matchCount++
							}
						}
						if matchCount == len(srcMainParts) {
							found = true
							return filepath.SkipAll
						}
					}
				}
			}
		}
		return nil
	})

	// 如果遍历过程中出错，仍然返回已经找到的结果
	return found
}

// HasNativeCode 检查项目是否包含native代码
// contentStr: 配置文件内容
// dirPath: 项目目录路径
// 返回: true表示包含native代码，false表示不包含
func HasNativeCode(contentStr, dirPath string) bool {
	// CheckexternalNativeBuild配置
	hasBuildConfig := strings.Contains(contentStr, "externalNativeBuild")
	if hasBuildConfig {
		return true
	}

	// Check是否有C/C++源文件
	return HasNativeSourceFiles(dirPath)
}

// getRecommendedCMakeVersionByAGP 根据AGP版本获取推荐的CMake版本
// agpVersion: AGP版本号
// 返回: 推荐的CMake版本号
func getRecommendedCMakeVersionByAGP(agpVersion string) string {
	// AGP版本到推荐CMake版本的映射表
	agpToCMakeMap := map[string]string{
		"4.0": "3.10.2",
		"7.0": "3.22.1",
	}

	// 提取主要版本号（如从7.0.4提取7.0）
	versionRegex := regexp.MustCompile(`^(\d+\.\d+)`)
	matches := versionRegex.FindStringSubmatch(agpVersion)
	if len(matches) >= 2 {
		mainVersion := matches[1]
		// 尝试直接匹配
		if cmakeVersion, exists := agpToCMakeMap[mainVersion]; exists {
			return cmakeVersion
		}

		// 如果没有精确匹配，尝试找到最接近且不大于当前版本的配置
		var closestVersion string
		var closestVersionFloat float64
		currentVersionFloat, err := strconv.ParseFloat(mainVersion, 64)
		if err == nil {
			for version := range agpToCMakeMap {
				versionFloat, err := strconv.ParseFloat(version, 64)
				if err == nil && versionFloat <= currentVersionFloat && versionFloat > closestVersionFloat {
					closestVersion = version
					closestVersionFloat = versionFloat
				}
			}
		}

		// 如果找到最接近的版本
		if closestVersion != "" {
			return agpToCMakeMap[closestVersion]
		}
	}

	// 如果无法确定，返回一个合理的默认值
	common.Log.Warningf("无法根据AGP版本 %s 确定推荐的CMake版本，返回默认值 3.18.1\n", agpVersion)
	return "3.18.1"
}

// GetNdkVersion 从配置文件中提取NDK版本或根据AGP版本推断
// contentStr: 配置文件内容
// filePath: 配置文件路径
// hasExternalCamkeBuild: 是否包含externalNativeBuild配置
// requirements: 构建工具需求结构
// extraInfo: 额外信息映射
func GetNdkVersion(contentStr string, filePath string,
	hasExternalCamkeBuild bool, requirements *common.BuildToolRequirement, extraInfo map[string]string) {
	// 先检测是否有 ndkVersion = flutter.ndkVersion 格式
	flutterNdkRegex := regexp.MustCompile(`(?i)ndkVersion\s*=\s*flutter\.ndkVersion`)
	if flutterNdkRegex.MatchString(contentStr) {
		common.Log.Infof("从%s中检测到ndkVersion = flutter.ndkVersion配置\n", filePath)
		common.OutputProject.Android.NDKFromOther = true
		requirements.NDKVersion = extraInfo[string(common.NDKVersion)]
	} else {
		// 使用正则表达式检测传统的ndkVersion配置
		ndkRegex := regexp.MustCompile(`(?i)ndkVersion\s*(=\s*)?(?:['"]([\d.]+)['"]|([\d.]+))`)
		hasNDKVersion := ndkRegex.MatchString(contentStr)
		common.Log.Infof("hasNDKVersion: %v  filePath: %s\n", hasNDKVersion, filePath)
		// 如果有ndkVersion配置，提取NDK版本
		if hasNDKVersion {
			common.Log.Debugf("从%s中检测到ndkVersion配置，开始提取NDKVersion\n", filePath)
			// 使用前面定义的正则表达式提取NDK版本
			ndkMatches := ndkRegex.FindStringSubmatch(contentStr)

			if len(ndkMatches) >= 3 {
				// 先确定使用哪个匹配组
				ndkVersion := ""
				if ndkMatches[2] != "" {
					ndkVersion = ndkMatches[2]
				} else if ndkMatches[3] != "" {
					ndkVersion = ndkMatches[3]
				}

				// ValidateNDK版本格式
				if ndkVersion != "" {
					validVersion := regexp.MustCompile(`^[0-9.]+$`).MatchString(ndkVersion)
					if !validVersion {
						common.Log.Infof("检测到非法NDK版本格式 %s，版本号应只包含数字和点\n", ndkVersion)
					} else {
						requirements.NDKVersion = ndkVersion
						common.Log.Infof("验证通过：NDK版本 %s 格式合法\n", ndkVersion)
						common.Log.Infof("从%s中提取NDKVersion: %s\n", filePath, requirements.NDKVersion)
					}
				}
			}
			if requirements.NDKVersion == "" {
				requirements.NDKVersion = extraInfo["ndkVersion"]
			}
		} else {
			common.OutputProject.Android.NDKNeedReConfig = true
			ndkVersion, err := GetNDKVersion(requirements.AGPVersion)
			if err == nil {
				requirements.NDKVersion = ndkVersion
			}
		}
	}
	if hasExternalCamkeBuild {
		cmakeRegex := regexp.MustCompile(`(?i)cmake\s*{[^}]*version\s*(=\s*)?['"]([\d.]+)['"][^}]*}`)
		cmakeMatches := cmakeRegex.FindStringSubmatch(contentStr)
		if len(cmakeMatches) >= 3 {
			cmakeVersion := cmakeMatches[2]
			requirements.CMakeVersion = cmakeVersion
			common.Log.Debugf("从%s中提取CMake版本: %s\n", filePath, cmakeVersion)
		} else {
			if requirements.AGPVersion != "" {
				recommendedCMakeVersion := getRecommendedCMakeVersionByAGP(requirements.AGPVersion)
				if recommendedCMakeVersion != "" {
					requirements.CMakeVersion = recommendedCMakeVersion
					common.Log.Debugf("根据AGP版本 %s 推断CMake版本: %s\n", requirements.AGPVersion, recommendedCMakeVersion)
				}
			}
		}
	}
}

func GetNDKVersion(agpVersion string) (string, error) {
	// 将AGP版本转换为整数表示
	common.Log.Debugf("检测到AGP版本%s\n", agpVersion)

	agpVersionInt, err := utils.ConvertAGPVersionToInt(agpVersion)
	common.Log.Debugf("AGP版本转换为整数表示: %d\n", agpVersionInt)
	if err != nil {
		return "", err
	}

	// 使用条件判断直接返回对应的最低版本
	if agpVersionInt >= 80700 {
		return "27.0.12077973", nil
	} else if agpVersionInt >= 80400 {
		return "26.1.10909125", nil
	} else if agpVersionInt >= 80000 {
		return "25.1.8937393", nil
	} else if agpVersionInt >= 70100 {
		return "23.1.7779620", nil
	} else {
		return "21.4.7075529", nil
	}
}
