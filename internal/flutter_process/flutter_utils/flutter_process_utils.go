package flutter_utils

import (
	"fmt"
	"os"
	"path/filepath"
	"pi/internal/common"
	"pi/internal/utils"
	"regexp"
	"strings"
)

// CheckFlutterInstallation 检查Flutter安装状态
func CheckFlutterInstallation(version string) (*common.FlutterInstallationStatus, error) {
	// 获取下载目录
	downloadPath := utils.GetDownloadDirectory("flutter")

	fvmInstallationPath := ""
	installationPath := ""
	isInstalled := false
	needCheckPath := false
	// 1. 检查PATH环境变量
	pathEnv := os.Getenv("PATH")
	// 使用filepath.SplitList处理跨平台的PATH分隔符
	pathDirs := filepath.SplitList(pathEnv)
	flutterNeedHomeEnv := ""
	for _, dir := range pathDirs {
		// Skip当前目录 "."
		if dir == "." || dir == "" {
			continue
		}
		// 根据操作系统类型选择检查flutter.bat(Windows)或flutter(Mac/Linux)
		isInstalled, installationPath = checkInstall(dir, version)
		if isInstalled {
			flutterNeedHomeEnv = filepath.Dir(dir)
			break
		}
	}
	if !isInstalled {
		flutterHomeEnv := os.Getenv("FLUTTER_HOME")
		if flutterHomeEnv != "" {
			homeExePath := filepath.Join(flutterHomeEnv, "bin")
			isInstalled, installationPath = checkInstall(homeExePath, version)
			flutterNeedHomeEnv = flutterHomeEnv
			needCheckPath = true
		}
	}

	// 2. 检查默认位置
	if !isInstalled {
		// Check是否已安装（默认位置）
		defalutPath := filepath.Join(downloadPath, version, "bin")
		needCheckPath = true
		flutterNeedHomeEnv = filepath.Join(downloadPath, version)
		isInstalled, installationPath = checkInstall(defalutPath, version)
	}

	// 3. 检查FVM位置
	if !isInstalled {
		// FVM通常安装在用户目录的.fvm/versions/下
		userHome, err := os.UserHomeDir()
		if err == nil {
			fvmInstallationPath = filepath.Join(userHome, ".fvm", "versions", version, "bin")
			flutterNeedHomeEnv = filepath.Join(userHome, ".fvm", "versions", version)
			isInstalled, installationPath = checkInstall(fvmInstallationPath, version)
			needCheckPath = true
		}
	}
	if isInstalled {
		utils.AddFlutterHomeToCmdExtra(flutterNeedHomeEnv)
	}
	return &common.FlutterInstallationStatus{
		Version:          version,
		IsInstalled:      isInstalled,
		InstallationPath: installationPath,
		NeedPath:         needCheckPath,
		DownloadPath:     downloadPath,
	}, nil
}

func checkInstall(dir string, version string) (isInstalled bool, installationPath string) {
	var flutterExe string
	if utils.GetSystemType() == utils.Windows {
		flutterExe = filepath.Join(dir, "flutter.bat")
	} else {
		flutterExe = filepath.Join(dir, "flutter")
	}
	if _, err := os.Stat(flutterExe); err == nil {
		flutterRootDir := filepath.Dir(dir)

		// 1. 检查根目录的version文件
		versionFilePath := filepath.Join(flutterRootDir, "version")

		// Checkversion文件是否存在
		if _, err := os.Stat(versionFilePath); err == nil {
			// 读取version文件内容
			versionContent, err := os.ReadFile(versionFilePath)
			if err == nil {
				// 去除版本号中的空白字符
				versionStr := strings.TrimSpace(string(versionContent))
				// Check版本是否匹配
				if strings.Contains(versionStr, version) {
					isInstalled = true
					installationPath = dir
				}
			}
		} else {
			// 2. 如果根目录version文件不存在，检查.dart_tool/version文件
			dartToolVersionPath := filepath.Join(flutterRootDir, ".dart_tool", "version")
			if _, err := os.Stat(dartToolVersionPath); err == nil {
				// 读取.dart_tool/version文件内容
				versionContent, err := os.ReadFile(dartToolVersionPath)
				if err == nil {
					// 去除版本号中的空白字符
					versionStr := strings.TrimSpace(string(versionContent))
					// Check版本是否匹配
					if strings.Contains(versionStr, version) {
						isInstalled = true
						installationPath = dir
					}
				}
			}
		}
	}
	return isInstalled, installationPath
}

// ProcessFlutterPackage 处理Flutter压缩包
func ProcessFlutterPackage(downloadPath string, fileName string, flutterVersion string) (string, error) {
	zipFilePath := filepath.Join(downloadPath, fileName)
	// 使用通用解压方法解压并确保目录名正确
	common.Log.Infof("开始解压Flutter包到: %s\n", downloadPath)
	contentDir, err := utils.UnzipTarAndEnsureDirectoryName(zipFilePath, downloadPath, flutterVersion, true)
	if err != nil {
		return "", fmt.Errorf("解压Flutter包失败: %v", err)
	}
	result := filepath.Join(downloadPath, flutterVersion)
	common.Log.Infof("Flutter包处理完成，内容目录: %s\n", contentDir)
	return result, nil
}

func CheckFlutterVersion() (bool, error) {
	dir := common.OutputProject.Flutter.Dir
	flutterCmd := "flutter"
	flutterHome := common.CmdExtra[common.FlutterHomeEnv]
	if utils.GetSystemType() == utils.Windows {
		flutterCmd = filepath.Join(flutterHome, "bin", "flutter.bat")
	} else {
		flutterCmd = filepath.Join(flutterHome, "bin", "flutter")
		// 为非Windows系统的flutter可执行文件添加运行权限
		if err := os.Chmod(flutterCmd, 0755); err != nil {
			common.Log.Errorf("为flutter可执行文件添加运行权限失败: %v\n", err)
		} else {
			common.Log.Infof("为flutter可执行文件添加运行权限成功: %s\n", flutterCmd)
		}
	}
	proxyEnv := make(map[string]string)
	if common.CheckIsChina() && common.GlobalProxyInfo.IsActive && common.GlobalProxyInfo.Address != "" {
		common.Log.Infof("为当前命令设置git代理: %s\n", common.GlobalProxyInfo.Address)
		proxyEnv["GIT_HTTP_PROXY"] = common.GlobalProxyInfo.Address
		proxyEnv["GIT_HTTPS_PROXY"] = common.GlobalProxyInfo.Address
		proxyEnv["HTTP_PROXY"] = common.GlobalProxyInfo.Address
		proxyEnv["HTTPS_PROXY"] = common.GlobalProxyInfo.Address
	}
	result, err := utils.ExecuteCommandWithRealtimeOutputWithEnv(flutterCmd,
		[]string{"pub", "get"}, dir, proxyEnv)
	fmt.Printf("\r\x1B[K")
	if err == nil {
		utils.PrintInfo("Flutter Version Check", "Success")
	} else {
		if checkFailResult(result) {
			utils.PrintInfo("Flutter Recheck Version", common.OutputProject.Flutter.FlutterVersion)
			return true, nil
		} else {
			fmt.Print(result)
			return false, err
		}
	}
	return false, nil
}

// DependencyConflict 表示依赖冲突信息
type DependencyConflict struct {
	PackageName    string
	PackageVersion string
	DependencyName string
	DependencyVer  string
}

// checkFailResult 检查构建失败结果，提取 SDK 版本要求或依赖冲突
// 返回是否匹配到版本要求，以及提取的 SDK 类型和版本号
func checkFailResult(result string) bool {
	// 查找 "SDK version" 模式
	// 例如: "requires SDK version >=2.17.6 <4.0.0"
	if idx := strings.Index(result, "which requires SDK version"); idx != -1 {
		// 提取 SDK version 后面的内容
		subStr := result[idx+len("which requires SDK version"):]
		subStr = strings.TrimSpace(subStr)

		// 查找版本号范围，格式如: >=2.17.6 <4.0.0
		// 使用正则表达式匹配版本号
		// 匹配 >=x.x.x 格式的版本号
		re := regexp.MustCompile(`>=([0-9]+\.[0-9]+\.[0-9]+)`)
		matches := re.FindStringSubmatch(subStr)
		if len(matches) >= 2 {
			version := matches[1]
			common.OutputProject.Flutter.FlutterVersion = GetFlutterVersionByEnv(version)
			return true
		}
	}

	// 查找依赖冲突模式
	// 例如: "flutter_localizations from sdk depends on meta 1.15.0 and anthropic_sdk_dart ^0.2.1 depends on meta ^1.16.0"
	if pkgName, pkgVersion := extractDependencyConflicts(result); pkgName != "" {
		// 根据 package 版本查找最低兼容的 Flutter 版本
		resolver := NewFlutterVersionResolver()
		minFlutterVersion := resolver.FindMinimumFlutterVersion(pkgName, pkgVersion)
		if minFlutterVersion != "" {
			common.OutputProject.Flutter.FlutterVersion = minFlutterVersion
			common.Log.Infof("检测到依赖冲突，推荐 Flutter 版本: %s (基于 %s %s)",
				minFlutterVersion, pkgName, pkgVersion)
		}
		return true
	}

	return false
}

// extractDependencyConflicts 从构建结果中提取依赖冲突信息
// 匹配 and 后面的内容，返回 dependencyName 和 version（去掉^符号）
func extractDependencyConflicts(result string) (string, string) {
	// 匹配模式: "... and package version depends on dependency version"
	// 例如: "flutter_localizations from sdk depends on meta 1.15.0 and anthropic_sdk_dart ^0.2.1 depends on meta ^1.16.0"
	// 提取 and 后面的 depends on 的 dependency 和 version: meta ^1.16.0
	re := regexp.MustCompile(`from\s+sdk\s+depends\s+on\s+\S+\s+\S+\s+and\s+\S+\s+\S+\s+depends\s+on\s+(\S+)\s+(\S+)`)
	matches := re.FindStringSubmatch(result)

	if len(matches) >= 3 {
		version := strings.TrimPrefix(matches[2], "^")
		version = strings.TrimRight(version, ",")
		return matches[1], version
	}

	return "", ""
}
