package android_utils

import (
	"path/filepath"
	"pi/internal/common"
	"pi/internal/utils"
)

// UpdateVSCodeSettings 更新或创建项目根目录下的.vscode/settings.json文件
// 添加或修改"flutter.sdk"和"dart.flutterSdkPath"配置，值为传入的sdkPath
// 如果已经存在且值相同，返回修改失败
func UpdateVSCodeSettings(rootDir string, jdkPath string) (bool, error) {
	// 定义.vscode目录和settings.json文件的路径
	settingsFile := utils.GetVSCodeSettingsPath(rootDir)
	// 将路径中的反斜杠替换为正斜杠，避免JSON转义问题
	normalizedSdkPath := filepath.ToSlash(jdkPath)
	// 准备要添加或修改的key-value
	keys := map[string]interface{}{
		common.KeyVSCodeJavaSettings: normalizedSdkPath,
	}
	return utils.EnsureJSONKeysExists(settingsFile, keys)
}

// UpdateGradleProperties 更新项目根目录下的gradle.properties文件
// 添加或修改Java相关配置
func UpdateGradleProperties(projectPath string, javaHome string, javaInstall string) error {
	gradlePropertiesPath := filepath.Join(projectPath, common.AndroidGradleProperties)
	// 添加或修改org.gradle.java.home配置
	_, err := utils.EnsureFileContainsLine(gradlePropertiesPath, "org.gradle.java.home", "=", javaHome, "")
	if err != nil {
		return err
	}
	// 如果javaInstall不为空，添加或修改org.gradle.java.installations.paths配置
	if javaInstall != "" {
		_, err = utils.EnsureFileContainsLine(gradlePropertiesPath, "org.gradle.java.installations.paths", "=", javaInstall, "")
		if err != nil {
			return err
		}
	}
	return nil
}

// UpdateProjectGradleConfig 更新项目的.gradle/config.properties文件
// 添加或修改java.home配置，并在修改时清理.idea目录
func UpdateProjectGradleConfig(projectPath string, javaHome string) (bool, error) {
	projectGradlePropertiesPath := filepath.Join(projectPath, ".gradle", "config.properties")
	modify, err := utils.EnsureFileContainsLine(projectGradlePropertiesPath, "java.home", "=", javaHome, "")
	if err != nil {
		return false, err
	}
	if modify {
		idea := filepath.Join(projectPath, ".idea")
		if utils.FileExists(idea) {
			utils.DeleteFile(idea)
		}
	}
	return modify, nil
}
