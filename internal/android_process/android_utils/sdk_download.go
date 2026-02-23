package android_utils

import (
	"fmt"
	"os"
	"path/filepath"
	"pi/internal/common"
	"pi/internal/utils"
)

// ProcessSDKPackage 处理下载的SDK包
func ProcessSDKPackage(downloadPath, fileName string) (string, error) {
	common.Log.Infof("开始处理Android SDK包: %s\n", fileName)
	downloadFilePath := filepath.Join(downloadPath, fileName)
	var ensureName, zipPath string
	if utils.GetSystemType() == utils.Darwin {
		zipPath = downloadPath
		ensureName = "tools"
	} else {
		zipPath = filepath.Join(downloadPath, "cmdline-tools")
		ensureName = "latest"
	}

	common.Log.Infof("解压SDK包到安装目录...\n")
	unzipDir, err := utils.UnzipTarAndEnsureDirectoryName(downloadFilePath, zipPath, ensureName, true)
	if err != nil {
		return "", fmt.Errorf("解压SDK包失败: %v", err)
	}
	// Validatelatest目录是否成功创建
	if _, err := os.Stat(unzipDir); os.IsNotExist(err) {
		return "", fmt.Errorf("%s目录创建失败: %s", ensureName, unzipDir)
	}

	common.Log.Infof("SDK安装完成！\n")
	result := fmt.Sprintf("SDK安装成功，路径: %s\n", downloadPath)
	return result, nil
}

// DownloadPlatformTools 下载指定版本的platform-tools
// version: platform-tools版本号，如"36.0.2"
// 返回下载结果和错误信息
func DownloadPlatformTools(version, sdkPath string) (string, error) {
	common.Log.Infof("开始下载platform-tools版本: %s\n", version)

	// 根据操作系统确定下载文件名
	systemType := utils.GetSystemType()
	var fileName string
	if systemType == utils.Windows {
		systemType = "win"
	}
	fileName = fmt.Sprintf("platform-tools_r%s-%s.zip", version, systemType)
	common.Log.Infof("确定下载文件名: %s\n", fileName)

	// 设置下载路径
	downloadPath := sdkPath
	common.Log.Infof("设置下载路径: %s\n", downloadPath)

	downloadURL := fmt.Sprintf("https://mirrors.cloud.tencent.com/AndroidSDK/%s", fileName)
	urls, err := utils.GetDownloadURLs(downloadURL)
	if err != nil {
		return "", err
	}
	common.Log.Infof("构建下载URL: %s\n", downloadURL)

	// Create下载任务
	downloadTask := &common.DownloadTask{
		FileName:      fileName,
		DownloadPath:  downloadPath,
		DownloadUrls:  urls,
		ComponentName: "Android Tools",
		Version:       version,
	}

	// 保存DownloadTask到JSON文件
	_, err = utils.SaveToJSONFile(downloadTask, utils.LogTypeDownloadPrepare)
	if err != nil {
		common.Log.Errorf("保存DownloadTask失败: %v\n", err)
	}

	common.Log.Infof("开始下载platform-tools...\n")
	// 开始下载
	if err := utils.StartDownload(downloadTask); err != nil {
		return "", fmt.Errorf("下载platform-tools失败: %v", err)
	}

	// Handle下载的文件
	result, err := ProcessPlatformToolsPackage(downloadPath, fileName)
	if err != nil {
		return "", fmt.Errorf("处理platform-tools包失败: %v", err)
	}
	return result, nil
}

// ProcessPlatformToolsPackage 处理下载的platform-tools包
func ProcessPlatformToolsPackage(downloadPath, fileName string) (string, error) {
	common.Log.Infof("开始处理platform-tools包: %s\n", fileName)
	downloadFilePath := filepath.Join(downloadPath, fileName)

	// 目标解压路径 - 直接解压到android-sdk目录
	targetPath := utils.GetDownloadDirectory("android-sdk")
	common.Log.Infof("解压platform-tools到: %s\n", targetPath)

	// 解压文件
	_, err := utils.UnzipTarAndEnsureDirectoryName(downloadFilePath, targetPath,
		"platform-tools", true)
	if err != nil {
		return "", fmt.Errorf("解压platform-tools包失败: %v", err)
	}

	common.Log.Infof("platform-tools安装完成！\n")
	result := "platform-tools安装成功\n"
	return result, nil
}
