package flutter_utils

import (
	"fmt"
	"os"
	"path/filepath"
	"pi/internal/common"
	"pi/internal/utils"
	"runtime"
)

// UpdateVSCodeSettings 更新或创建项目根目录下的.vscode/settings.json文件
// 添加或修改"flutter.sdk"和"dart.flutterSdkPath"配置，值为传入的sdkPath
// 如果已经存在且值相同，返回修改失败
func UpdateVSCodeSettings(rootDir string, sdkPath string) (bool, error) {
	// 定义.vscode目录和settings.json文件的路径
	settingsFile := utils.GetVSCodeSettingsPath(rootDir)
	// 将路径中的反斜杠替换为正斜杠，避免JSON转义问题
	normalizedSdkPath := filepath.ToSlash(sdkPath)

	// 准备要添加或修改的key-value
	keys := map[string]interface{}{
		common.FlutterSdkKey:         normalizedSdkPath,
		common.DartFlutterSdkPathKey: normalizedSdkPath,
	}

	updated, err := utils.EnsureJSONKeysExists(settingsFile, keys)
	if err != nil {
		return false, err
	}

	// 如果没有修改，返回失败
	if !updated {
		return false, nil
	}

	return true, nil
}

// CreateFlutterCommand 创建flutter可运行命令，方便用户执行flutter pub get等操作
// 支持Windows和macOS平台
// 返回值：(是否修改了文件, 错误)
func CreateFlutterCommand(projectDir, flutterHome string) (bool, error) {
	if flutterHome == "" {
		return false, fmt.Errorf("flutterHome is empty")
	}

	// 根据操作系统创建不同的命令文件
	if runtime.GOOS == "windows" {
		// Windows平台：创建flutter.bat文件
		flutterCmdPath := filepath.Join(projectDir, "flutter.bat")
		flutterExePath := filepath.Join(flutterHome, "bin", "flutter.bat")

		// Createflutter.bat文件，指向实际的flutter命令
		cmdContent := fmt.Sprintf("@echo off\nREM Flutter command wrapper\nREM This file points to the actual Flutter SDK\n\nif \"%%~1\"==\"\" (\necho Flutter command wrapper\necho This file points to: %s\necho Usage: flutter [command]\nexit /b 1\n)\n\ncall \"%s\" %%*\n", flutterExePath, flutterExePath)

		// Check文件是否存在且内容相同
		if existingContent, err := os.ReadFile(flutterCmdPath); err == nil {
			if string(existingContent) == cmdContent {
				common.Log.Infof("flutter可运行命令已存在且内容相同，无需修改: %s\n", flutterCmdPath)
				return false, nil
			}
		}

		err := os.WriteFile(flutterCmdPath, []byte(cmdContent), 0755)
		if err != nil {
			return false, err
		}

		common.Log.Infof("已为项目根目录添加flutter可运行命令: %s\n", flutterCmdPath)
		common.Log.Infof("该命令指向实际Flutter SDK: %s\n", flutterExePath)
	} else if runtime.GOOS == "darwin" {
		// macOS平台：创建flutter.sh文件
		flutterCmdPath := filepath.Join(projectDir, "flutter.sh")
		flutterExePath := filepath.Join(flutterHome, "bin", "flutter")

		// Createflutter.sh文件，指向实际的flutter命令
		cmdContent := fmt.Sprintf("#!/bin/bash\n# Flutter command wrapper\n# This file points to the actual Flutter SDK\n\nif [ $# -eq 0 ]; then\necho 'Flutter command wrapper'\necho 'This file points to: %s'\necho 'Usage: ./flutter.sh [command]'\nexit 1\nfi\n\n\"%s\" \"$@\"\n", flutterExePath, flutterExePath)

		// Check文件是否存在且内容相同
		if existingContent, err := os.ReadFile(flutterCmdPath); err == nil {
			if string(existingContent) == cmdContent {
				common.Log.Infof("flutter可运行命令已存在且内容相同，无需修改: %s\n", flutterCmdPath)
				return false, nil
			}
		}

		err := os.WriteFile(flutterCmdPath, []byte(cmdContent), 0755)
		if err != nil {
			return false, err
		}

		common.Log.Infof("已为项目根目录添加flutter可运行命令: %s\n", flutterCmdPath)
		common.Log.Infof("该命令指向实际Flutter SDK: %s\n", flutterExePath)
	}

	return true, nil
}
