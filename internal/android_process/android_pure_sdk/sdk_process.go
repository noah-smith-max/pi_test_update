package android_pure_sdk

import (
	"os"
	"path/filepath"
	"pi/internal/android_process/android_utils"
	"pi/internal/common"
	"pi/internal/utils"
)

// SDKProcess 处理Android SDK相关任务
func SDKProcess(rootDir string) error {
	sdkInfo, _ := android_utils.FindExistSDK(rootDir)
	result := &common.ProcessResult{
		Result: "ok",
	}
	if sdkInfo.SDKPath == "" {
		sdkInfo.SDKPath = android_utils.GetAndroidSDKPath()
		common.OutputProject.Android.SDKPath = sdkInfo.SDKPath
		common.Log.Infof("[执行SDK下载]\n")
		common.Log.Infof("开始准备下载所需Android SDK...\n")

		// 获取默认镜像配置
		mirrorConfig := common.GetDefaultMirrorConfig()
		systemType := utils.GetSystemType()
		var fileName string

		// 获取所有SDK镜像源URL
		downloadUrls := mirrorConfig.GetMirrorURLs("android-sdk_" + systemType)

		// 根据操作系统类型选择下载文件名
		fileName = "android-sdk.zip"
		if systemType == "windows" {
			fileName = "android-win-sdk.zip"
		}

		// CreateDownloadTask
		downloadTask := &common.DownloadTask{
			FileName:      fileName,
			DownloadPath:  sdkInfo.SDKPath,
			DownloadUrls:  downloadUrls,
			ComponentName: "Android SDK",
			Version:       "latest",
		}

		// 保存DownloadTask到JSON文件
		taskFilePath, err := utils.SaveToJSONFile(downloadTask, utils.LogTypeDownloadPrepare)
		if err != nil {
			common.Log.Errorf("save DownloadTask fail: %v\n", err)
		} else {
			common.Log.Infof("DownloadTask save to: %s\n", taskFilePath)
			common.Log.Infof("prepare download: %s\n", "")
			common.Log.Infof("download path: %s\n", downloadTask.DownloadPath)
			common.Log.Infof("available download sources: %d\n", len(downloadUrls))
			err := utils.StartDownload(downloadTask)
			if err != nil {
				common.Log.Errorf("download fail: %v\n", err)
				return err
			}
			processLog, err := android_utils.ProcessSDKPackage(
				downloadTask.DownloadPath, downloadTask.FileName)
			if err != nil {
				common.Log.Errorf("deal file error: %v\n", err)
				return err
			} else {
				common.Log.Infof("deal file success: %+v\n", processLog)
			}
		}
		utils.PrintInstall("Android Tools", "latest")
	} else {
		utils.PrintInstall("Android Tools", "latest")
	}
	if utils.GetSystemType() == utils.Darwin {
		result.Paths = append(result.Paths, filepath.Join(sdkInfo.SDKPath, "tools"))
	} else {
		result.Paths = append(result.Paths, filepath.Join(sdkInfo.SDKPath, "cmdline-tools", "latest", "bin"))
	}
	// 使用新的方法将ANDROID_HOME添加到cmdExtra
	utils.AddAndroidHomeToCmdExtra(sdkInfo.SDKPath)
	// 不再使用Paths返回ANDROID_HOME，避免分割处理

	// Check并下载platform-tools
	if err := ensurePlatformToolsInstalled(sdkInfo.SDKPath); err != nil {
		common.Log.Warningf("platform-tools下载或安装失败: %v\n", err)
		// 不中断主流程，只记录警告
	}
	return nil
}

// ensurePlatformToolsInstalled 确保platform-tools已安装
// 如果未安装，则下载并安装最新版本
// 返回错误信息
func ensurePlatformToolsInstalled(sdkPath string) error {
	common.Log.Infof("检查platform-tools安装状态...\n")

	common.Log.Infof("SDK路径: %s\n", sdkPath)

	// Checkplatform-tools目录是否存在
	platformToolsPath := filepath.Join(sdkPath, "platform-tools")
	common.Log.Infof("检查platform-tools路径: %s\n", platformToolsPath)

	// Check是否存在关键文件（如adb）
	var keyExecutable string
	if utils.GetSystemType() == "windows" {
		keyExecutable = filepath.Join(platformToolsPath, "adb.exe")
	} else {
		keyExecutable = filepath.Join(platformToolsPath, "adb")
	}

	common.Log.Infof("检查关键可执行文件: %s\n", keyExecutable)
	if _, err := os.Stat(keyExecutable); err == nil {
		common.Log.Infof("platform-tools已安装，跳过下载\n")
		common.ExtraPath[common.AndroidAdbPath] = platformToolsPath
		return nil
	}

	common.Log.Infof("platform-tools未安装或不完整，开始下载...\n")
	// 下载最新版本的platform-tools (36.0.2)
	// 根据用户提供的信息，这是最新版本
	_, err := android_utils.DownloadPlatformTools("36.0.2", sdkPath)
	utils.PrintInstall("Android Tools", "36.0.2")
	if err != nil {
		return err
	}
	if _, err = os.Stat(keyExecutable); err == nil {
		common.Log.Infof("platform-tools已安装，跳过下载\n")
		common.ExtraPath[common.AndroidAdbPath] = platformToolsPath
		return nil
	} else {
		return err
	}
}
