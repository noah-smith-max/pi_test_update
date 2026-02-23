package utils

import (
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"strings"

	"pi/internal/common"
)

// IsSameDirectory 判断两个路径字符串是否指向同一个目录
// 该函数会处理不同操作系统的文件分隔符差异，并进行标准化比较
func IsSameDirectory(path1, path2 string) bool {
	// 对于Windows根路径的特殊处理
	// Check是否都是Windows根路径格式
	isRootPath1 := len(path1) == 2 && path1[1] == ':'
	isRootPath2 := len(path2) == 2 && path2[1] == ':'

	// 如果两者都是根路径格式，并且驱动器字母相同（不区分大小写）
	if isRootPath1 && isRootPath2 {
		return strings.EqualFold(string(path1[0]), string(path2[0]))
	}

	// 一个是根路径格式，另一个可能是带分隔符的根路径
	if isRootPath1 && len(path2) == 3 && path2[1] == ':' && path2[2] == filepath.Separator {
		return strings.EqualFold(string(path1[0]), string(path2[0]))
	}
	if isRootPath2 && len(path1) == 3 && path1[1] == ':' && path1[2] == filepath.Separator {
		return strings.EqualFold(string(path1[0]), string(path2[0]))
	}

	// 标准化路径，解析相对路径、处理分隔符等
	normPath1 := NormalizePath(path1)
	normPath2 := NormalizePath(path2)

	// 对于Windows，进行不区分大小写的比较
	// 对于其他系统（如Mac/Unix），使用标准的区分大小写的比较
	if runtime.GOOS == "windows" {
		return strings.EqualFold(normPath1, normPath2)
	} else {
		return normPath1 == normPath2
	}
}

// NormalizePath 标准化路径字符串，处理不同操作系统的分隔符和路径格式
func NormalizePath(path string) string {
	// 使用filepath.Clean标准化路径，解析相对路径、处理多余分隔符等
	cleanPath := filepath.Clean(path)

	// 对于Windows根路径的特殊处理
	// Windows中，"d:"和"d:\"指向同一个位置
	if len(cleanPath) == 2 && cleanPath[1] == ':' {
		// 添加分隔符，确保根路径格式一致
		cleanPath += string(filepath.Separator)
	}

	return cleanPath
}

// ConvertPathSeparator 将路径中的分隔符转换为指定的分隔符类型
// toWindows: true表示转换为Windows风格（反斜杠），false表示转换为Unix风格（正斜杠）
func ConvertPathSeparator(path string, toWindows bool) string {
	if toWindows {
		// 转换为Windows风格
		return strings.ReplaceAll(path, "/", "\\")
	} else {
		// 转换为Unix风格
		return strings.ReplaceAll(path, "\\", "/")
	}
}

// EnsureTrailingSeparator 确保路径以系统分隔符结尾
func EnsureTrailingSeparator(path string) string {
	if !strings.HasSuffix(path, string(filepath.Separator)) {
		return path + string(filepath.Separator)
	}
	return path
}

// RemoveTrailingSeparator 移除路径末尾的系统分隔符
func RemoveTrailingSeparator(path string) string {
	return strings.TrimSuffix(path, string(filepath.Separator))
}

// IsSymlinkFile 检查指定路径是否为符号链接文件或Windows连接点
func IsSymlinkFile(path string) bool {
	// 使用Go标准库的os.Lstat来检测符号链接，这是跨平台的方法
	fileInfo, err := os.Lstat(path)
	if err != nil {
		return false
	}

	// Check文件模式是否为符号链接
	if fileInfo.Mode()&os.ModeSymlink != 0 {
		return true
	}

	if fileInfo.Mode()&os.ModeIrregular != 0 {
		return true
	}
	return false
}

func EnsurePiPath() string {
	piPath := GetPiPath()
	// 确保piPath目录存在
	if err := os.MkdirAll(piPath, 0755); err != nil {
		common.Log.Errorf("Failed to create piPath directory: %v\n", err)
	}
	// CheckpiPath是否在PATH中
	piPathInPath := IsPathInSystemPath(piPath)
	if !piPathInPath {
		common.Log.Infof("Adding piPath to system PATH: %s\n", piPath)
		AddPathToSystem(piPath)
	}
	return piPath
}

// findExecutablePath 按照Windows PATH优先级查找可执行文件
// sourceDir: 搜索目录
// baseName: 可执行文件基础名称（不含扩展名）
// returns: 找到的可执行文件完整路径
func findExecutablePath(sourceDir, baseName string) string {
	if runtime.GOOS == "windows" {
		// Windows下按照PATH环境变量中定义的扩展名优先级查找
		extensions := []string{".exe", ".cmd", ".bat", ".com"}
		for _, ext := range extensions {
			fullPath := filepath.Join(sourceDir, baseName+ext)
			if FileExists(fullPath) {
				common.Log.Infof("Found executable: %s\n", fullPath)
				return fullPath
			}
		}
		return ""
	} else {
		fullPath := filepath.Join(sourceDir, baseName)
		if FileExists(fullPath) {
			common.Log.Infof("Found executable: %s\n", fullPath)
			return fullPath
		}
	}
	return ""
}

// EnsureWrapperScript 为可执行文件创建包装脚本
// sourceDir: 可执行文件所在目录
// targetDir: 包装脚本创建目录
// exeName: 可执行文件名称
// appName: 应用名称（用于日志）
func EnsureWrapperScript(sourceDir, targetDir, exeName string, needPrint bool) (bool, error) {
	appName := CapitalizeFirstLetter(exeName)
	cmdName := exeName
	// 确定实际可执行文件路径（按照Windows PATH优先级查找）
	filePath := findExecutablePath(sourceDir, exeName)
	if filePath == "" {
		return false, fmt.Errorf("executable %s not found in %s", exeName, sourceDir)
	}
	// 确定包装脚本名称
	if runtime.GOOS == "windows" {
		cmdName = exeName + ".cmd"
	}
	wrapperPath := filepath.Join(targetDir, cmdName)

	// Check包装脚本是否已存在且包含正确路径
	if FileExists(wrapperPath) {
		// 文件存在，读取内容
		content, err := os.ReadFile(wrapperPath)
		if err == nil && strings.Contains(string(content), filePath) {
			// 文件包含正确路径
			common.Log.Infof("Wrapper script for %s already exists with correct path at %s\n", exeName, wrapperPath)
			if needPrint {
				PrintConfig(appName, false)
			}
			return false, nil
		}
		common.Log.Infof("Wrapper script for %s exists but has wrong content, deleting and recreating...\n", exeName)
		if err := os.Remove(wrapperPath); err != nil {
			common.Log.Errorf("Failed to delete old wrapper script: %v\n", err)
		}
	}

	// Create新的包装脚本
	if runtime.GOOS == "windows" {
		// 在Windows上创建.cmd包装脚本
		wrapperContent := fmt.Sprintf(`@echo off
"%s" %%*`, filePath)
		if err := os.WriteFile(wrapperPath, []byte(wrapperContent), 0644); err != nil {
			common.Log.Errorf("Failed to create wrapper script for %s: %v\n", exeName, err)
		} else {
			common.Log.Infof("Created wrapper script for %s at %s\n", exeName, wrapperPath)
		}
	} else {
		// 在其他系统上创建shell包装脚本
		wrapperContent := fmt.Sprintf(`#!/bin/bash
"%s" "$@"`, filePath)
		if err := os.WriteFile(wrapperPath, []byte(wrapperContent), 0755); err != nil {
			common.Log.Errorf("Failed to create wrapper script for %s: %v\n", exeName, err)
		} else {
			common.Log.Infof("Created wrapper script for %s at %s\n", exeName, wrapperPath)
		}
	}
	if needPrint {
		PrintConfig(appName, true)
	}
	return true, nil
}

// FindExecutableInPath 在系统PATH中查找可执行文件
// exeName: 可执行文件名称（不含扩展名）
// returns: 找到的可执行文件完整路径，如果未找到则返回空字符串
func FindExecutableInPath(exeName string) string {
	// 获取系统PATH环境变量
	pathEnv := os.Getenv("PATH")
	if pathEnv == "" {
		return ""
	}

	// 分割PATH为目录列表
	pathDirs := strings.Split(pathEnv, string(os.PathListSeparator))

	// 遍历PATH中的每个目录
	for _, dir := range pathDirs {
		if dir == "" {
			continue
		}

		// Check该目录中是否存在可执行文件
		if runtime.GOOS == "windows" {
			// Windows下检查常见扩展名
			extensions := []string{".exe", ".cmd", ".bat", ".com"}
			for _, ext := range extensions {
				fullPath := filepath.Join(dir, exeName+ext)
				if FileExists(fullPath) {
					common.Log.Infof("Found executable %s in PATH: %s\n", exeName, fullPath)
					return fullPath
				}
			}
		} else {
			// 其他系统直接检查
			fullPath := filepath.Join(dir, exeName)
			if FileExists(fullPath) && isExecutable(fullPath) {
				common.Log.Infof("Found executable %s in PATH: %s\n", exeName, fullPath)
				return fullPath
			}
		}
	}

	return ""
}

// isExecutable 检查文件是否为可执行文件（非Windows系统）
func isExecutable(path string) bool {
	if runtime.GOOS == "windows" {
		return true // Windows通过扩展名判断，不需要权限检查
	}

	fileInfo, err := os.Stat(path)
	if err != nil {
		return false
	}

	// Check文件权限是否包含执行权限
	return fileInfo.Mode().Perm()&0111 != 0
}

// GetVSCodeSettingsPath 构建项目根目录下的 VSCode settings.json 文件路径
// rootDir: 项目根目录
// returns: .vscode/settings.json 文件的完整路径
func GetVSCodeSettingsPath(rootDir string) string {
	return filepath.Join(rootDir, ".vscode", "settings.json")
}

// FindExistingFile 在指定目录中查找第一个存在的文件
// dir: 要搜索的目录
// filenames: 要查找的文件名列表，按优先级顺序
// returns: 第一个存在的文件的完整路径，如果没有找到则返回空字符串
func FindExistingFile(dir string, filenames []string) string {
	for _, filename := range filenames {
		fullPath := filepath.Join(dir, filename)
		if FileExists(fullPath) {
			return fullPath
		}
	}
	return ""
}
