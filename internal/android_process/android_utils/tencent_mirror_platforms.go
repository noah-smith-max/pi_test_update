package android_utils

import (
	"fmt"
	"pi/internal/common"
	"strings"
)

// TencentMirrorPlatforms 包含腾讯云镜像源中实际存在的platform版本
// 键为android-XX格式，值为XX_rYY格式的修订版本
var TencentMirrorPlatforms = map[string]string{
	"android-14": "14_r03",
	"android-15": "15_r05",
	"android-16": "16_r05",
	"android-17": "17_r02",
	"android-18": "18_r03",
	"android-19": "19_r04",
	"android-20": "20_r02",
	"android-21": "21_r02",
	"android-22": "22_r02",
	"android-23": "23_r03",
	"android-24": "24_r02",
	"android-25": "25_r03",
	"android-26": "26_r02",
	"android-27": "27_r01",
	"android-28": "28_r06",
	"android-29": "29_r05",
	"android-30": "30_r03",
	"android-31": "31_r02",
	"android-32": "32_r01",
	"android-33": "33_r01",
	"android-34": "34_r01",
	"android-35": "35_r01",
	"android-36": "36_r01",
}

// TencentMirrorCMake 包含腾讯云镜像源中实际存在的CMake版本
// 元素为简化的版本号（如3.22.1, 3.18.1, 3.10.2等）
var TencentMirrorCMake = []string{
	"3.30.4", "3.30.5", "3.31.0", "3.31.1",
	"3.31.4", "3.31.5", "3.31.6", "4.0.2", "4.0.3",
	"4.1.0", "4.1.1", "4.1.2",
	"3.30.3", "3.22.1", "3.10.2",
}

// isPlatformSupported 检查API级别是否受支持
func isPlatformSupported(apiLevel string) bool {
	_, exists := TencentMirrorPlatforms[apiLevel]
	return exists
}

// GetTencentPlatformDownloadURL 根据平台版本获取实际存在的下载地址
// 返回下载URL和文件名，如果找不到则返回空字符串
func GeRawPlatformDownloadURL(version string) (string, string) {
	// 从map中获取完整的修订版本信息
	revisionInfo := TencentMirrorPlatforms[version]
	// 使用下划线(_)分割获取第一个内容的数字
	parts := strings.Split(revisionInfo, "_")
	prefix := "android"
	if len(parts) > 0 {
		// 尝试将第一个部分转换为整数
		var firstNumber int
		if _, err := fmt.Sscanf(parts[0], "%d", &firstNumber); err == nil {
			// 判断数字是否大于等于23
			if firstNumber >= 23 {
				prefix = "platform"
			}
		}
	}
	if revisionInfo == "34_r01" {
		revisionInfo = "34-ext12_r01"
	}

	// 根据API级别和修订版本构建下载URL
	url := fmt.Sprintf("https://dl.google.com/android/repository/AndroidSDK/%s-%s.zip", prefix, revisionInfo)
	fileName := fmt.Sprintf("%s-%s.zip", prefix, revisionInfo)
	return url, fileName
}

func GetTencentPlatformDownloadURL(version string) (string, string) {
	// Checkversion是否在TencentMirrorPlatforms中
	if !isPlatformSupported(version) {
		return "", ""
	}

	// 从map中获取完整的修订版本信息
	revisionInfo := TencentMirrorPlatforms[version]

	// 使用下划线(_)分割获取第一个内容的数字
	parts := strings.Split(revisionInfo, "_")
	prefix := "android"
	if len(parts) > 0 {
		// 尝试将第一个部分转换为整数
		var firstNumber int
		if _, err := fmt.Sscanf(parts[0], "%d", &firstNumber); err == nil {
			// 判断数字是否大于等于23
			if firstNumber >= 23 {
				prefix = "platform"
			}
		}
	}
	if revisionInfo == "34_r01" {
		revisionInfo = "34-ext12_r01"
	}

	// 根据API级别和修订版本构建下载URL
	url := fmt.Sprintf("https://mirrors.cloud.tencent.com/AndroidSDK/%s-%s.zip", prefix, revisionInfo)
	fileName := fmt.Sprintf("%s-%s.zip", prefix, revisionInfo)
	return url, fileName
}

// TencentMirrorNDK 包含腾讯云镜像源中实际存在的NDK版本
// 元素为简化的版本号（如11, 21b等），通过函数推导完整的下载URL
var TencentMirrorNDK = []string{
	"10e", "11", "11b", "11c", "12", "12b", "12c",
	"13", "13b", "14", "14b", "15", "15b", "15c",
	"16", "16b", "17", "17b", "17c", "18b",
	"19", "19c", "20", "20b",
	"21", "21b", "21c", "21d", "21e", "22", "22b",
	"23", "23b", "23c", "24", "25", "25b", "25c",
	"26", "26b", "26c", "26d", "27", "27b",
	"27c", "27d", "28", "28b", "28c", "29",
}

// GetTencentBuildToolsDownloadURL 获取腾讯云镜像源的build-tools下载链接
func GetBuildToolsDownloadURLs(buildToolsVersion string, opSystem string) ([]string, string) {
	common.Log.Infof("[日志] 获取build-tools下载地址key %s, 操作系统 %s \n", buildToolsVersion, opSystem)
	// 优化逻辑：当版本号以.0.0结尾时，去掉这个结尾
	processedVersion := buildToolsVersion
	if strings.HasSuffix(buildToolsVersion, ".0.0") {
		processedVersion = buildToolsVersion[:len(buildToolsVersion)-4] // 去掉最后的".0.0"
	}
	if strings.HasSuffix(buildToolsVersion, ".0") {
		processedVersion = buildToolsVersion[:len(buildToolsVersion)-2] // 去掉最后的".0"
	}

	urls := []string{}
	rawUrl := fmt.Sprintf("https://dl.google.com/android/repository/build-tools_r%s_%s.zip", processedVersion, opSystem)
	if buildToolsVersion == "30.0.2" {
		switch opSystem {
		case "macosx":
			rawUrl = "https://dl.google.com/android/repository/5a6ceea22103d8dec989aefcef309949c0c42f1d.build-tools_r30.0.2-macosx.zip"
		case "windows":
			rawUrl = "https://dl.google.com/android/repository/efbaa277338195608aa4e3dbd43927e97f60218c.build-tools_r30.0.2-windows.zip"
		}
	}
	if common.CheckIsChina() {
		if opSystem != "linux" && (processedVersion == "30.0.3" ||
			processedVersion == "30.0.2" || processedVersion == "31" || processedVersion == "36") {
			// do nothing
		} else {
			split := "-"
			// CheckprocessedVersion的大版本号是否大于等于35
			if isMainVersionGreaterOrEqual(processedVersion, 35) {
				split = "_"
			}
			url := fmt.Sprintf("https://mirrors.cloud.tencent.com/AndroidSDK/build-tools_r%s%s%s.zip", processedVersion, split, opSystem)
			urls = append(urls, url)
		}
	}
	urls = append(urls, rawUrl)
	fileName := fmt.Sprintf("build-tools_r%s-%s.zip", processedVersion, opSystem)
	return urls, fileName
}

// isMainVersionGreaterOrEqual 检查版本号的大版本号是否大于等于指定值
func isMainVersionGreaterOrEqual(version string, target int) bool {
	// 提取大版本号（如 "35.0.0" 提取为 "35"）
	var mainVersion int
	_, err := fmt.Sscanf(version, "%d", &mainVersion)
	if err != nil {
		return false
	}
	return mainVersion >= target
}

// GetRawNDKDownloadURL 根据NDK版本和操作系统类型获取实际存在的下载地址
// 返回下载URL和文件名，如果找不到则返回空字符串
func GetRawNDKDownloadURL(version, osType string) (string, string) {
	ndkVersion := strings.TrimPrefix(version, "r")
	converResult := false
	// Check是否需要转换完整版本号
	if ndkVersion, converResult = convertFullVersionToShort(ndkVersion); converResult {
		common.Log.Infof("[日志] 将完整NDK版本 %s 转换为简化版本 %s\n", version, ndkVersion)
	}
	// 构建基础文件名
	baseName := fmt.Sprintf("android-ndk-r%s-%s", ndkVersion, osType)

	// 判断是否需要添加-x86_64后缀（23及以上版本不需要）
	hasX8664Suffix := true
	// 提取主版本号进行比较
	var mainVersion int
	fmt.Sscanf(ndkVersion, "%d", &mainVersion)
	if mainVersion >= 23 {
		hasX8664Suffix = false
	}

	// 构建完整的文件名和URL
	fileName := baseName + ".zip"
	if hasX8664Suffix {
		fileName = baseName + "-x86_64.zip"
	}
	rawUrl := fmt.Sprintf("https://dl.google.com/android/repository/%s", fileName)
	return rawUrl, fileName
}

func GetTencentNDKDownloadURL(version, osType string) (string, string) {
	common.Log.Infof("[日志] 获取NDK下载地址，版本: %s, 操作系统: %s \n", version, osType)

	// Check版本是否在支持列表中的函数
	isVersionSupported := func(v string) bool {
		for _, supportedVersion := range TencentMirrorNDK {
			if supportedVersion == v {
				return true
			}
		}
		return false
	}

	// 标准化版本号，移除前缀'r'
	ndkVersion := strings.TrimPrefix(version, "r")
	converResult := false
	// Check是否需要转换完整版本号
	if ndkVersion, converResult = convertFullVersionToShort(ndkVersion); converResult {
		common.Log.Infof("[日志] 将完整NDK版本 %s 转换为简化版本 %s\n", version, ndkVersion)
	}

	// Check转换后的版本是否存在于支持列表中
	if !isVersionSupported(ndkVersion) {
		// utils.HandleUnsupportedMirrorComponent(common.CTNDK, ndkVersion)
		common.Log.Warningf("[警告] 未找到NDK版本 %s \n", ndkVersion)
		return "", ""
	}

	// 构建基础文件名
	baseName := fmt.Sprintf("android-ndk-r%s-%s", ndkVersion, osType)

	// 判断是否需要添加-x86_64后缀（23及以上版本不需要）
	hasX8664Suffix := true
	// 提取主版本号进行比较
	var mainVersion int
	fmt.Sscanf(ndkVersion, "%d", &mainVersion)
	if mainVersion >= 23 {
		hasX8664Suffix = false
	}

	// 构建完整的文件名和URL
	fileName := baseName + ".zip"
	if hasX8664Suffix {
		fileName = baseName + "-x86_64.zip"
	}
	url := fmt.Sprintf("https://mirrors.cloud.tencent.com/AndroidSDK/%s", fileName)
	return url, fileName
}

func convertFullVersionToShort(fullVersion string) (string, bool) {
	// Check是否包含小数点
	if !strings.Contains(fullVersion, ".") {
		return "", false
	}

	// 分割版本号，获取前两部分
	parts := strings.Split(fullVersion, ".")
	if len(parts) < 2 {
		return "", false
	}

	mainVersion := parts[0]
	minorVersionStr := parts[1]

	// 转换次要版本号为整数
	var minorVersion int
	if _, err := fmt.Sscanf(minorVersionStr, "%d", &minorVersion); err != nil {
		return "", false
	}

	// 根据次要版本号添加后缀
	var suffix string
	switch minorVersion {
	case 0:
		suffix = "" // .0 无后缀
	case 1:
		suffix = "b"
	case 2:
		suffix = "c"
	case 3:
		suffix = "d"
	case 4:
		suffix = "e"
	default:
		return "", false
	}

	return mainVersion + suffix, true
}

// isCMakeSupported 检查CMake版本是否受支持
func isCMakeSupported(version string) bool {
	for _, supportedVersion := range TencentMirrorCMake {
		if supportedVersion == version {
			return true
		}
	}
	return false
}

// GetTencentCMakeDownloadURL 获取CMake的腾讯云镜像下载地址
func GetTencentCMakeDownloadURL(rawURL string) string {
	tencentUrl := strings.Replace(rawURL,
		"https://dl.google.com/android/repository",
		"https://mirrors.cloud.tencent.com/AndroidSDK", 1)
	return tencentUrl
}
