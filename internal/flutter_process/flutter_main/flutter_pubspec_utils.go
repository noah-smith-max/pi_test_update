package flutter_main

import (
	"fmt"
	"path/filepath"
	"pi/internal/common"
	"pi/internal/utils"
	"regexp"
)

func ModifyFlutterSdkVersion(projectPath string, newVersion string) (bool, error) {
	// 构建pubspec.yaml文件的完整路径
	pubspecPath := filepath.Join(projectPath, "pubspec.yaml")

	// Check文件是否存在
	if !utils.FileExists(pubspecPath) {
		return false, fmt.Errorf("pubspec.yaml文件不存在: %s", pubspecPath)
	}

	// Create临时文件，写入更新后的内容
	oldVersion := ""
	tempFilePath, err := utils.ProcessFileWithLineHandler(pubspecPath, func(line string) (string, bool, error) {
		// 使用正则表达式处理Flutter SDK版本更新逻辑
		return handleSdkVersionLine(line, newVersion, &oldVersion)
	})
	if err != nil {
		return false, err
	}

	// 执行文件替换操作
	err = utils.ReplaceFile(pubspecPath, tempFilePath)
	if err != nil {
		return false, err
	}

	return true, nil
}

// handleSdkVersionLine 处理一行文本，查找并更新SDK版本
// line: 当前行文本
// newVersion: 新的SDK版本
// oldVersion: 用于存储找到的旧版本
// 返回值: 处理后的行，是否更新，可能的错误
func handleSdkVersionLine(line string, newVersion string, oldVersion *string) (string, bool, error) {
	// 使用正则表达式查找SDK版本
	sdkRegex := regexp.MustCompile(`^(\s*)sdk:\s*["']?(.*?)["']?\s*$`)
	match := sdkRegex.FindStringSubmatch(line)
	if match != nil {
		*oldVersion = match[2]
		// 更新版本号
		newLine := fmt.Sprintf("%ssdk: '%s'", match[1], newVersion)
		common.Log.Infof("已将Flutter SDK版本从 '%s' 更新为 '%s'", *oldVersion, newVersion)
		return newLine, true, nil
	}

	return line, false, nil
}
