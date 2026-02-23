package android_utils

import (
	"os"
	"path/filepath"
	"pi/internal/common"
	"pi/internal/utils"
)

func FindExistSDK(rootDir string) (common.SDKInfo, error) {
	sdkInfo := common.SDKInfo{}
	// 调用SDK检测器扫描项目中的SDK配置
	statusResult := &common.SDKInstallationStatus{}
	var err error
	if sdkInfo, err = scanSDKConfiguration(rootDir); err != nil {
		return sdkInfo, err
	}
	if sdkInfo.SDKPath == "" {
		sdkInfo.SDKPath = GetAndroidSDKPath()
	}

	// Check安装状态 - 使用SDK安装检查功能
	if statusResult, err = CheckSDKInstallation(sdkInfo.SDKPath); err != nil {
		common.Log.Debugf("检查Android SDK时出错: %v\n", err)
	}
	if !statusResult.IsInstalled {
		sdkInfo.SDKPath = ""
		common.Log.Infof("检测到项目中的SDK配置无效%s\n", sdkInfo.SDKPath)
	} else {
		common.OutputProject.Android.SDKPath = sdkInfo.SDKPath
	}
	return sdkInfo, nil
}

// scanSDKConfiguration 扫描项目中的SDK配置信息
func scanSDKConfiguration(rootDir string) (sdk common.SDKInfo, err error) {
	common.Log.Infof("scan Android SDK config\n")
	sdkInfo := common.SDKInfo{
		ProjectPath: rootDir,
	}

	sdkPath := os.Getenv("ANDROID_HOME")
	if sdkPath != "" && !utils.GetConfig().TestMode {
		common.Log.Infof("find ANDROID_HOME env: %s\n", sdkPath)
		if sdkInfo.SDKPath == "" {
			sdkInfo.SDKPath = sdkPath
			return sdkInfo, nil
		} else {
			// Check路径是否相同
			if utils.IsSameDirectory(sdkInfo.SDKPath, sdkPath) {
				common.Log.Infof("ANDROID_HOME env SDK path same as local.properties: %s\n", sdkPath)
			} else {
				common.Log.Warningf("ANDROID_HOME env SDK path diff from local.properties: %s\n", sdkPath)
				sdkInfo.SDKPath = sdkPath
			}
		}
		return sdkInfo, nil
	} else {
		if sdkInfo.SDKPath != "" {
			return sdkInfo, nil
		}
	}
	return sdkInfo, nil
}

// CheckSDKInstallation 检查SDK是否已安装
func CheckSDKInstallation(sdkPath string) (*common.SDKInstallationStatus, error) {
	status := &common.SDKInstallationStatus{
		Version:          "",
		FileName:         "",
		DownloadURL:      "",
		IsInstalled:      false,
		InstallationPath: "",
		DownloadPath:     "",
	}

	// 如果已有SDK路径，验证其有效性
	if sdkPath != "" {
		isValid, err := isValidAndroidSDKPath(sdkPath)
		if err != nil {
			common.Log.Debugf("check Android SDK path failed: %v\n", err)
			return status, nil
		}

		if isValid {
			status.IsInstalled = true
			status.InstallationPath = sdkPath
			common.Log.Infof("find valid Android SDK path: %s\n", sdkPath)
		}
	}

	return status, nil
}

// isValidAndroidSDKPath 验证Android SDK路径是否有效
func isValidAndroidSDKPath(sdkPath string) (bool, error) {
	common.Log.Infof("check Android SDK directory structure: %s\n", sdkPath)

	// 获取当前系统类型
	systemType := utils.GetSystemType()
	common.Log.Infof("current system type: %s\n", systemType)

	// 定义不同操作系统上可能的有效SDK目录结构
	// 对于Mac和Windows，使用更灵活的检查方式
	possibleDirs := []string{
		// 现代SDK结构 (Android Studio 4.0+)
		filepath.Join(sdkPath, "cmdline-tools", "latest"),
		// 较旧的SDK结构
		filepath.Join(sdkPath, "cmdline-tools"),
	}

	// 对于Windows，额外检查一些可能的目录
	if systemType == utils.Windows {
		possibleDirs = append(possibleDirs,
			filepath.Join(sdkPath, "tools"), // 旧版工具目录
		)
	}

	// 对于Mac，额外检查一些可能的目录
	if systemType == utils.Darwin {
		possibleDirs = append(possibleDirs,
			filepath.Join(sdkPath, "tools"),
		)
	}

	// Check是否存在至少一个核心目录
	hasRequiredDir := false
	for _, dir := range possibleDirs {
		info, err := os.Stat(dir)
		if err == nil && info.IsDir() {
			common.Log.Infof("find valid Android SDK directory: %s\n", dir)
			hasRequiredDir = true
			break // Find一个有效目录就足够了
		}
	}

	// 如果没有找到核心目录，记录所有检查过的路径以便调试
	if !hasRequiredDir {
		common.Log.Infof("not find valid Android SDK directory structure, checked paths:\n")
		for _, dir := range possibleDirs {
			_, err := os.Stat(dir)
			common.Log.Infof("- %s (exist: %v)\n", dir, os.IsExist(err))
		}
		common.Log.Debugf("not find valid Android SDK directory structure, checked paths:\n")
		return false, nil
	}

	common.Log.Infof("Android SDK directory structure check pass\n")
	return true, nil
}
