package flutter_utils

import (
	"fmt"
	"strings"
)

// cleanDartVersion 清理Dart版本号，去除构建信息和额外的描述
// 例如: "3.10.0 (build 3.10.0-290.4.beta)" -> "3.10.0"
// "^3.10.0" -> "3.10.0"
func cleanDartVersion(version string) string {
	// 去除^前缀
	if strings.HasPrefix(version, "^") {
		version = version[1:]
	}

	// 去除括号中的构建信息
	if idx := strings.Index(version, " ("); idx > 0 {
		version = version[:idx]
	}

	// 去除可能的beta、dev等标记
	parts := strings.Split(version, "-")
	return parts[0]
}

// GetFlutterVersionsByDartNumber 根据Dart版本数字获取对应的Flutter版本数字
// dartVersionNum: Dart版本对应的5位数格式，如31001表示3.10.1
// 返回值: 5位数格式的Flutter版本数字，格式为[major(1位)*10000 + minor(2位)*100 + patch(2位)]
// 使用>=操作符进行版本匹配，从高到低检查，返回匹配的Flutter版本
func GetFlutterVersionsByDartNumber(dartVersionNum int) int {
	// 从高到低检查版本号，使用>=操作符
	if dartVersionNum >= 31001 { // 3.10.1及以上版本
		return 33803 // 3.38.3
	} else if dartVersionNum >= 31000 { // 3.10.0及以上
		return 33802 // 3.38.2
	} else if dartVersionNum >= 30902 { // 3.9.2及以上
		return 33507 // 3.35.7 ~ 3.35.4
	} else if dartVersionNum >= 30901 { // 3.9.1及以上
		return 33503 // 3.35.3
	} else if dartVersionNum >= 30900 { // 3.9.0及以上
		return 33502 // 3.35.2
	} else if dartVersionNum >= 30802 { // 3.8.2及以上
		return 33209 // 3.32.9
	} else if dartVersionNum >= 30801 { // 3.8.1及以上
		return 33208 // 3.32.8
	} else if dartVersionNum >= 30800 { // 3.8.0及以上
		return 33200 // 3.32.0
	} else if dartVersionNum >= 30703 { // 3.7.3及以上
		return 32904 // 3.29.4
	} else if dartVersionNum >= 30702 { // 3.7.2及以上
		return 32903 // 3.29.3
	} else if dartVersionNum >= 30701 { // 3.7.1及以上
		return 32902 // 3.29.2
	} else if dartVersionNum >= 30700 { // 3.7.0及以上
		return 32901 // 3.29.1
	} else if dartVersionNum >= 30603 { // 3.6.3及以上
		return 32705 // 3.27.5
	} else if dartVersionNum >= 30602 { // 3.6.2及以上
		return 32704 // 3.27.4
	} else if dartVersionNum >= 30601 { // 3.6.1及以上
		return 32703 // 3.27.3
	} else if dartVersionNum >= 30600 { // 3.6.0及以上
		return 32701 // 3.27.1
	} else if dartVersionNum >= 30504 { // 3.5.4及以上
		return 32405 // 3.24.5
	} else if dartVersionNum >= 30503 { // 3.5.3及以上
		return 32403 // 3.24.3
	} else if dartVersionNum >= 30502 { // 3.5.2及以上
		return 32402 // 3.24.2
	} else if dartVersionNum >= 30501 { // 3.5.1及以上
		return 32401 // 3.24.1
	} else if dartVersionNum >= 30500 { // 3.5.0及以上
		return 32400 // 3.24.0
	} else if dartVersionNum >= 30404 { // 3.4.4及以上
		return 32203 // 3.22.3
	} else if dartVersionNum >= 30403 { // 3.4.3及以上
		return 32202 // 3.22.2
	} else if dartVersionNum >= 30401 { // 3.4.1及以上
		return 32201 // 3.22.1
	} else if dartVersionNum >= 30400 { // 3.4.0及以上
		return 32200 // 3.22.0
	} else if dartVersionNum >= 30304 { // 3.3.4及以上
		return 31906 // 3.19.6
	} else if dartVersionNum >= 30303 { // 3.3.3及以上
		return 31905 // 3.19.5
	} else if dartVersionNum >= 30302 { // 3.3.2及以上
		return 31904 // 3.19.4
	} else if dartVersionNum >= 30301 { // 3.3.1及以上
		return 31903 // 3.19.3
	} else if dartVersionNum >= 30300 { // 3.3.0及以上
		return 31902 // 3.19.2 ~ 3.19.0
	} else if dartVersionNum >= 30206 { // 3.2.6及以上
		return 31609 // 3.16.9
	} else if dartVersionNum >= 30205 { // 3.2.5及以上
		return 31608 // 3.16.8
	} else if dartVersionNum >= 30204 { // 3.2.4及以上
		return 31607 // 3.16.7
	} else if dartVersionNum >= 30203 { // 3.2.3及以上
		return 31606 // 3.16.6
	} else if dartVersionNum >= 30202 { // 3.2.2及以上
		return 31602 // 3.16.2
	} else if dartVersionNum >= 30201 { // 3.2.1及以上
		return 31601 // 3.16.1
	} else if dartVersionNum >= 30200 { // 3.2.0及以上
		return 31600 // 3.16.0
	} else if dartVersionNum >= 30105 { // 3.1.5及以上
		return 31309 // 3.13.9
	} else if dartVersionNum >= 30104 { // 3.1.4及以上
		return 31308 // 3.13.8
	} else if dartVersionNum >= 30103 { // 3.1.3及以上
		return 31307 // 3.13.7
	} else if dartVersionNum >= 30102 { // 3.1.2及以上
		return 31305 // 3.13.5
	} else if dartVersionNum >= 30101 { // 3.1.1及以上
		return 31303 // 3.13.3
	} else if dartVersionNum >= 30100 { // 3.1.0及以上
		return 31302 // 3.13.2
	} else if dartVersionNum >= 30006 { // 3.0.6及以上
		return 31006 // 3.10.6
	} else if dartVersionNum >= 30005 { // 3.0.5及以上
		return 31005 // 3.10.5
	} else if dartVersionNum >= 30003 { // 3.0.3及以上
		return 31004 // 3.10.4
	} else if dartVersionNum >= 30002 { // 3.0.2及以上
		return 31002 // 3.10.2
	} else if dartVersionNum >= 30001 { // 3.0.1及以上
		return 31001 // 3.10.1
	} else if dartVersionNum >= 30000 { // 3.0.0及以上
		return 31000 // 3.10.0
	} else if dartVersionNum >= 21906 { // 2.19.6及以上
		return 30712 // 3.7.12
	} else if dartVersionNum >= 21905 { // 2.19.5及以上
		return 30708 // 3.7.8
	} else if dartVersionNum >= 21904 { // 2.19.4及以上
		return 30707 // 3.7.7
	} else if dartVersionNum >= 21903 { // 2.19.3及以上
		return 30706 // 3.7.6
	} else if dartVersionNum >= 21902 { // 2.19.2及以上
		return 30705 // 3.7.5
	} else if dartVersionNum >= 21901 { // 2.19.1及以上
		return 30701 // 3.7.1
	} else if dartVersionNum >= 21900 { // 2.19.0及以上
		return 30700 // 3.7.0
	} else if dartVersionNum >= 21806 { // 2.18.6及以上
		return 30310 // 3.3.10
	} else if dartVersionNum >= 21805 { // 2.18.5及以上
		return 30309 // 3.3.9
	} else if dartVersionNum >= 21804 { // 2.18.4及以上
		return 30308 // 3.3.8
	} else if dartVersionNum >= 21802 { // 2.18.2及以上
		return 30306 // 3.3.6
	} else if dartVersionNum >= 21801 { // 2.18.1及以上
		return 30302 // 3.3.2
	} else if dartVersionNum >= 21800 { // 2.18.0及以上
		return 30301 // 3.3.1
	} else if dartVersionNum >= 21706 { // 2.17.6及以上
		return 30005 // 3.0.5
	} else if dartVersionNum >= 21705 { // 2.17.5及以上
		return 30004 // 3.0.4
	} else if dartVersionNum >= 21703 { // 2.17.3及以上
		return 30002 // 3.0.2
	} else if dartVersionNum >= 21701 { // 2.17.1及以上
		return 30001 // 3.0.1
	} else if dartVersionNum >= 21700 { // 2.17.0及以上
		return 30000 // 3.0.0
	} else if dartVersionNum >= 21602 { // 2.16.2及以上
		return 21005 // 2.10.5
	} else if dartVersionNum >= 21601 { // 2.16.1及以上
		return 21003 // 2.10.3
	} else if dartVersionNum >= 21600 { // 2.16.0及以上
		return 21000 // 2.10.0
	} else if dartVersionNum >= 21501 { // 2.15.1及以上
		return 20801 // 2.8.1
	} else if dartVersionNum >= 21500 { // 2.15.0及以上
		return 20800 // 2.8.0
	} else if dartVersionNum >= 21404 { // 2.14.4及以上
		return 20503 // 2.5.3
	} else if dartVersionNum >= 21403 { // 2.14.3及以上
		return 20502 // 2.5.2
	} else if dartVersionNum >= 21402 { // 2.14.2及以上
		return 20501 // 2.5.1
	} else if dartVersionNum >= 21400 { // 2.14.0及以上
		return 20500 // 2.5.0
	} else if dartVersionNum >= 21304 { // 2.13.4及以上
		return 20203 // 2.2.3
	} else if dartVersionNum >= 21303 { // 2.13.3及以上
		return 20202 // 2.2.2
	} else if dartVersionNum >= 21301 { // 2.13.1及以上
		return 20201 // 2.2.1
	} else if dartVersionNum >= 21300 { // 2.13.0及以上
		return 20200 // 2.2.0
	} else if dartVersionNum >= 21203 { // 2.12.3及以上
		return 20006 // 2.0.6
	} else if dartVersionNum >= 21202 { // 2.12.2及以上
		return 20004 // 2.0.4
	} else if dartVersionNum >= 21201 { // 2.12.1及以上
		return 20002 // 2.0.2
	} else if dartVersionNum >= 21200 { // 2.12.0及以上
		return 20001 // 2.0.1
	} else if dartVersionNum >= 21004 { // 2.10.4及以上
		return 12204 // 1.22.4
	} else if dartVersionNum >= 21003 { // 2.10.3及以上
		return 12203 // 1.22.3
	} else if dartVersionNum >= 21002 { // 2.10.2及以上
		return 12202 // 1.22.2
	} else if dartVersionNum >= 21001 { // 2.10.1及以上
		return 12201 // 1.22.1
	} else if dartVersionNum >= 21000 { // 2.10.0及以上
		return 12200 // 1.22.0
	} else if dartVersionNum >= 20902 { // 2.9.2及以上
		return 12004 // 1.20.4
	} else if dartVersionNum >= 20901 { // 2.9.1及以上
		return 12002 // 1.20.2
	} else if dartVersionNum >= 20900 { // 2.9.0及以上
		return 12001 // 1.20.1
	}
	// 如果没有找到匹配项，返回默认值
	return 12001
}

// GetFlutterVersionsByAndroidGradleVersion 根据Gradle版本数字获取对应的Flutter版本数字
// gradleVersionNum: Gradle版本对应的5位数格式，如81402表示8.14.2
// 返回值: 5位数格式的Flutter版本数字，格式为[major(1位)*10000 + minor(2位)*100 + patch(2位)]
// 使用>=操作符进行版本匹配，从高到低检查，返回匹配的Flutter版本
// 对于相同的Gradle版本，取较小的Flutter版本
func GetFlutterVersionsByAndroidGradleVersion(gradleVersionNum int) int {
	// 从高到低检查版本号，使用>=操作符
	if gradleVersionNum >= 81400 { // 8.14.0及以上版本
		return 33802 // 3.38.2 (取较小的版本)
	} else if gradleVersionNum >= 81200 { // 8.12.0及以上
		return 33200 // 3.32.0 (取较小的版本)
	} else if gradleVersionNum >= 81002 { // 8.10.2及以上
		return 32700 // 3.27.0 (取较小的版本)
	} else if gradleVersionNum >= 80300 { // 8.3.0及以上
		return 32403 // 3.24.3
	} else if gradleVersionNum >= 70603 { // 7.6.3及以上
		return 31900 // 3.19.0 (取较小的版本)
	} else if gradleVersionNum >= 70600 { // 7.6.0及以上
		return 31600 // 3.16.0 (取较小的版本)
	} else if gradleVersionNum >= 70500 { // 7.5.0及以上
		return 30700 // 3.7.0
	} else if gradleVersionNum >= 70300 { // 7.3.0及以上
		return 21000 // 2.10.0
	} else if gradleVersionNum >= 70002 { // 7.0.2及以上
		return 20800 // 2.8.0
	} else if gradleVersionNum >= 60700 { // 6.7.0及以上
		return 20000 // 2.0.0
	} else if gradleVersionNum >= 60101 { // 6.1.1及以上
		return 12200 // 1.22.0
	} else if gradleVersionNum >= 50602 { // 5.6.2及以上
		return 11700 // 1.17.0 (取较小的版本)
	}
	// 如果没有找到匹配项，返回默认值
	return 11700
}

func GetFlutterVersionByEnv(ver string) string {
	return NumToVersionString(GetFlutterVersionsByDartNumber(
		ConvertStringVersionToNumber(ver)))
}

func GetFlutterVersionByAndroidGradleVersion(ver string) string {
	return NumToVersionString(GetFlutterVersionsByAndroidGradleVersion(
		ConvertStringVersionToNumber(ver)))
}

// ConvertStringVersionToNumber 将字符串格式的版本号转换为5位数的数字格式
// version: 字符串格式的版本号，如 "3.10.1" 或 "8.14"
// 返回值: 5位数格式的版本号
func ConvertStringVersionToNumber(version string) int {
	// 清理版本号
	parts := strings.Split(cleanDartVersion(version), ".")
	if len(parts) == 0 {
		return 0
	}

	// Parse各部分版本号
	major := 0
	minor := 0
	patch := 0

	if len(parts[0]) > 0 {
		fmt.Sscanf(parts[0], "%d", &major)
	}
	if len(parts) > 1 && len(parts[1]) > 0 {
		fmt.Sscanf(parts[1], "%d", &minor)
	}
	if len(parts) > 2 && len(parts[2]) > 0 {
		fmt.Sscanf(parts[2], "%d", &patch)
	}

	// 构建5位数版本号
	return major*10000 + minor*100 + patch
}
func NumToVersionString(versionNum int) string {
	major := versionNum / 10000
	minor := (versionNum % 10000) / 100
	patch := versionNum % 100
	return fmt.Sprintf("%d.%d.%d", major, minor, patch)
}
