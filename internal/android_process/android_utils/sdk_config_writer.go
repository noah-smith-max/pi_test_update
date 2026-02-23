package android_utils

import (
	"path/filepath"
	"pi/internal/utils"
)

// UpdateSdkLocalProperties 更新或创建项目的local.properties文件中的sdk.dir配置
func UpdateSdkLocalProperties(projectPath, sdkPath string) (bool, error) {
	// 标准化路径分隔符，将反斜杠替换为正斜杠
	normalizedSdkPath := filepath.ToSlash(sdkPath)
	return utils.UpdateFileProperties(projectPath, "local.properties", "sdk.dir", normalizedSdkPath)
}

// UpdateNDKProperties 更新或创建项目的local.properties文件中的ndk.dir配置
func UpdateNDKProperties(projectPath, ndkPath string) (bool, error) {
	// 标准化路径分隔符，将反斜杠替换为正斜杠
	normalizedNdkPath := filepath.ToSlash(ndkPath)
	return utils.UpdateFileProperties(projectPath, "local.properties", "ndk.dir", normalizedNdkPath)
}
