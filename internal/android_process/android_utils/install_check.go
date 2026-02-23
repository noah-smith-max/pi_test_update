package android_utils

import (
	"os"
	"path/filepath"
	"pi/internal/common"
	"pi/internal/utils"
	"strings"
	"time"
)

func GetFilePathForGradle() string {
	// 返回Gradle包装器期望的标准位置 - 使用用户主目录下的.gradle/wrapper/dists
	// 这是gradlew程序会查找的标准位置之一
	homeDir, err := os.UserHomeDir()
	if err != nil {
		common.Log.Infof("警告: 获取用户主目录失败: %v\n", err)
	}
	gradleUserHome := os.Getenv("GRADLE_USER_HOME")
	if gradleUserHome == "" {
		gradleUserHome = filepath.Join(homeDir, ".gradle")
	}

	// 返回标准的Gradle分发存储路径
	return filepath.Join(gradleUserHome, "wrapper", "dists")
}
func CheckGradleInstallation(version string, distributionUrl string) (*common.GradleInstallationStatus, error) {
	status := &common.GradleInstallationStatus{
		Version:   version,
		Timestamp: time.Now().Format(time.RFC3339),
	}
	status.IsInstalled = false

	// 使用pathManager获取gradleHome路径，这里不需要直接读取环境变量
	gradleHome := GetFilePathForGradle()
	status.DownloadPath = gradleHome // 同时将gradleHome作为下载目录
	neededDirName := utils.CalculateGradleHash(distributionUrl)

	// 从URL中提取文件名，然后去掉扩展名
	// 例如: https://mirrors.cloud.tencent.com/gradle/gradle-7.6.4-all.zip -> gradle-7.6.4-all
	filename := filepath.Base(distributionUrl) // 先获取文件名部分
	subDir := strings.TrimSuffix(filename, filepath.Ext(filename))
	neededDir := filepath.Join(gradleHome, subDir, neededDirName)
	status.InstallationPath = neededDir
	// 使用utils包中的CheckGradleInstallationDirectory函数替代
	if exists := utils.CheckGradleInstallationDirectory(neededDir); exists {
		status.IsInstalled = true
		return status, nil
	}
	return status, nil
}
