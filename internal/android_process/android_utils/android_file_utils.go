package android_utils

import "path/filepath"

// GetGradleWrapperPropertiesPath 构建项目根目录下的 gradle-wrapper.properties 文件路径
// rootDir: 项目根目录
// returns: gradle/wrapper/gradle-wrapper.properties 文件的完整路径
func GetGradleWrapperPropertiesPath(rootDir string) string {
	return filepath.Join(rootDir, "gradle", "wrapper", "gradle-wrapper.properties")
}
