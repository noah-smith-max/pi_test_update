package android_utils

import (
	"pi/internal/common"
	"regexp"
)

// IsNDKRequired 检测是否需要配置NDK
// contentStr: 配置文件内容
// returns: 是否需要配置NDK
func IsNDKRequired(contentStr string) bool {
	// 检测是否存在ndk闭包
	ndkClosureRegex := regexp.MustCompile(`\bndk\b\s*{`)
	if ndkClosureRegex.MatchString(contentStr) {
		common.Log.Infof("检测到ndk闭包，需要配置NDK\n")
		return true
	}

	// 检测是否存在jniDebuggable配置
	jniDebuggableRegex := regexp.MustCompile(`\bjniDebuggable\b`)
	if jniDebuggableRegex.MatchString(contentStr) {
		common.Log.Infof("检测到jniDebuggable配置，需要配置NDK\n")
		return true
	}

	common.Log.Infof("未检测到需要NDK的配置\n")
	return false
}
