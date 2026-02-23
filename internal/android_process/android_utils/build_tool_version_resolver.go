package android_utils

import (
	"pi/internal/common"
	"pi/internal/utils"
	"strconv"
	"strings"
)

// 注意：AGPVersionToBuildToolVersionMap已被废弃，现在直接在GetMinBuildToolVersion函数中使用条件判断

// GetMinBuildToolVersion 根据AGP版本获取对应的最低Build Tools版本
// 直接通过整数比较返回对应的最低版本
func GetMinBuildToolVersion(agpVersion string) (string, error) {
	// 将AGP版本转换为整数表示
	common.Log.Debugf("从%s中检测到AGP版本配置，开始提取AGPVersion\n", agpVersion)

	agpVersionInt, err := utils.ConvertAGPVersionToInt(agpVersion)
	common.Log.Debugf("AGP版本转换为整数表示: %d\n", agpVersionInt)
	if err != nil {
		return "", err
	}

	// 使用条件判断直接返回对应的最低版本
	if agpVersionInt >= 90000 {
		return "36.0.0", nil
	} else if agpVersionInt >= 80800 {
		return "35.0.0", nil
	} else if agpVersionInt >= 80200 {
		return "34.0.0", nil
	} else if agpVersionInt >= 80100 {
		return "33.0.1", nil
	} else if agpVersionInt >= 70100 {
		return "30.0.3", nil
	} else if agpVersionInt >= 40200 {
		return "30.0.2", nil
	} else if agpVersionInt >= 40000 {
		return "29.0.2", nil
	} else if agpVersionInt >= 30200 {
		return "28.0.3", nil
	} else if agpVersionInt >= 30100 {
		return "27.0.3", nil
	} else {
		// 其他版本返回最低的26.0.2
		return "26.0.2", nil
	}
}

// 注意：convertAGPVersionToInt函数已移至utils包中，使用utils.ConvertAGPVersionToInt替代

// compareVersions 比较两个版本号
// 这个函数现在只用于比较BuildTools版本字符串
// 返回1如果v1 > v2，返回-1如果v1 < v2，返回0如果相等
// 注意：只比较到较短版本的位数，避免不必要的比较
func compareVersions(v1, v2 string) int {
	parts1 := strings.Split(v1, ".")
	parts2 := strings.Split(v2, ".")

	// 只比较到较短版本的位数
	minLen := len(parts1)
	if len(parts2) < minLen {
		minLen = len(parts2)
	}

	for i := 0; i < minLen; i++ {
		num1, _ := strconv.Atoi(parts1[i])
		num2, _ := strconv.Atoi(parts2[i])

		if num1 > num2 {
			return 1
		} else if num1 < num2 {
			return -1
		}
	}

	// 如果前面的部分都相等，则返回0
	return 0
}

// ResolveBuildToolVersion 根据输入的buildToolVersion和AGP version获取最终的buildToolVersion
// 规则：如果输入的buildToolVersion小于对应AGP版本的最低版本，使用最低版本；否则使用输入的版本
func ResolveBuildToolVersion(agpVersion, inputBuildToolVersion string) (string, error) {
	// 获取对应AGP版本的最低Build Tools版本
	minBuildToolVersion, err := GetMinBuildToolVersion(agpVersion)
	if err != nil {
		return "", err
	}
	if inputBuildToolVersion == "" {
		return minBuildToolVersion, nil
	}
	// 比较输入版本与最低版本
	comparison := compareVersions(inputBuildToolVersion, minBuildToolVersion)
	if comparison < 0 {
		// 输入版本低于最低版本，返回最低版本
		return minBuildToolVersion, nil
	}

	// 输入版本不低于最低版本，返回输入版本
	return inputBuildToolVersion, nil
}
