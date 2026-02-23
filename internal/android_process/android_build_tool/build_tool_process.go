package android_build_tool

import (
	"fmt"
	"os"
	"path/filepath"
	"pi/internal/android_process/android_utils"
	"pi/internal/common"
	"pi/internal/utils"
	"runtime"
	"strings"
)

// BuildToolProcess 处理Android Build Tools相关任务
// rootDir: 项目根目录
// sdkPath: Android SDK安装路径
// extraInfo: 额外信息，包含gradleVersion
// 返回: 处理结果和可能的错误
func BuildToolProcess(rootDir string, extraInfo map[string]string) (*common.ProcessResult, error) {
	sdkPath := common.OutputProject.Android.SDKPath

	common.Log.Infof("[开始处理Android Build Tools]\n")
	result := &common.ProcessResult{}
	for _, requiredTool := range common.OutputProject.Android.AndroidItem {
		if utils.GetConfig().TestMode {
			// 使用filepath.Join进行跨平台路径构建
			if requiredTool.BuildToolsVersion != "" {
				if err := utils.SetupTestModeSymlinks(
					filepath.Join("android-sdk", "build-tools", requiredTool.BuildToolsVersion)); err != nil {
					common.Log.Errorf("设置软链接失败: %v\n", err)
				}
			}
			if requiredTool.PlatformVersion != "" {
				if err := utils.SetupTestModeSymlinks(
					filepath.Join("android-sdk", "platforms", fmt.Sprintf("android-%s", requiredTool.PlatformVersion))); err != nil {
					common.Log.Errorf("设置软链接失败: %v\n", err)
				}
			}
			if requiredTool.NDKVersion != "" {
				if err := utils.SetupTestModeSymlinks(
					filepath.Join("android-sdk", "ndk", requiredTool.NDKVersion)); err != nil {
					common.Log.Errorf("设置软链接失败: %v\n", err)
				}
			}
			if requiredTool.CMakeVersion != "" {
				if err := utils.SetupTestModeSymlinks(
					filepath.Join("android-sdk", "cmake", requiredTool.CMakeVersion)); err != nil {
					common.Log.Errorf("设置软链接失败: %v\n", err)
				}
			}
			if utils.GetConfig().TestModeConfig.TestStep == 0 {
				return result, nil
			}
		}
	}
	// 步骤1: 汇总所有类型的依赖版本
	common.Log.Infof("[2/4] 正在检查当前SDK配置...\n")

	// 按类型汇总依赖版本
	componentsByType := make(map[common.ComponentType][]string)
	// 用于去重的辅助map
	addedVersions := make(map[common.ComponentType]map[string]bool)
	for _, requiredTool := range common.OutputProject.Android.AndroidItem {
		// 确保去重map已初始化
		if _, exists := addedVersions[common.CTBuildTools]; !exists {
			addedVersions[common.CTBuildTools] = make(map[string]bool)
		}
		if _, exists := addedVersions[common.CTPlatforms]; !exists {
			addedVersions[common.CTPlatforms] = make(map[string]bool)
		}
		if _, exists := addedVersions[common.CTNDK]; !exists {
			addedVersions[common.CTNDK] = make(map[string]bool)
		}
		if _, exists := addedVersions[common.CTCMake]; !exists {
			addedVersions[common.CTCMake] = make(map[string]bool)
		}

		// 汇总build-tools版本，确保不重复
		if requiredTool.BuildToolsVersion != "" {
			if _, exists := componentsByType[common.CTBuildTools]; !exists {
				componentsByType[common.CTBuildTools] = []string{}
			}
			if !addedVersions[common.CTBuildTools][requiredTool.BuildToolsVersion] {
				componentsByType[common.CTBuildTools] = append(componentsByType[common.CTBuildTools], requiredTool.BuildToolsVersion)
				addedVersions[common.CTBuildTools][requiredTool.BuildToolsVersion] = true
			}
		}
		if common.OutputProject.Android.CompileSdkFromOther && extraInfo[string(common.CompileSdk)] != "" {
			// flutter 可能在process时,更新了版本号
			requiredTool.PlatformVersion = extraInfo[string(common.CompileSdk)]
		}
		// 汇总platforms版本，确保不重复
		if requiredTool.PlatformVersion != "" {
			if _, exists := componentsByType[common.CTPlatforms]; !exists {
				componentsByType[common.CTPlatforms] = []string{}
			}
			if !addedVersions[common.CTPlatforms][requiredTool.PlatformVersion] {
				componentsByType[common.CTPlatforms] = append(componentsByType[common.CTPlatforms], requiredTool.PlatformVersion)
				addedVersions[common.CTPlatforms][requiredTool.PlatformVersion] = true
			}
		}
		if common.OutputProject.Android.NDKFromOther && extraInfo[string(common.NDKVersion)] != "" {
			requiredTool.NDKVersion = extraInfo[string(common.NDKVersion)]
		}
		// 汇总NDK版本，确保不重复
		if requiredTool.NDKVersion != "" {
			if _, exists := componentsByType[common.CTNDK]; !exists {
				componentsByType[common.CTNDK] = []string{}
			}
			if !addedVersions[common.CTNDK][requiredTool.NDKVersion] {
				componentsByType[common.CTNDK] = append(componentsByType[common.CTNDK], requiredTool.NDKVersion)
				addedVersions[common.CTNDK][requiredTool.NDKVersion] = true
			}
		}

		// 汇总CMake版本，确保不重复
		if requiredTool.CMakeVersion != "" {
			if _, exists := componentsByType[common.CTCMake]; !exists {
				componentsByType[common.CTCMake] = []string{}
			}
			if !addedVersions[common.CTCMake][requiredTool.CMakeVersion] {
				componentsByType[common.CTCMake] = append(componentsByType[common.CTCMake], requiredTool.CMakeVersion)
				addedVersions[common.CTCMake][requiredTool.CMakeVersion] = true
			}
		}
	}

	// 步骤2: 按类型逐个处理依赖
	allSatisfied := true
	var allMissingTools []common.MissingComponent
	for componentType, versions := range componentsByType {
		common.Log.Infof("\n处理类型: %s，共%d个版本\n", componentType, len(versions))
		// 使用新的函数签名直接处理多个版本
		satisfied, missingTools := checkRequirementsSatisfied(sdkPath, componentType, versions)
		if !satisfied {
			allSatisfied = false
			allMissingTools = append(allMissingTools, missingTools...)
		}
	}

	// 步骤3: 处理所有缺失的组件
	if !allSatisfied {
		common.Log.Infof("[3/4] 发现缺失的组件，开始下载...\n")
		downloadResult, err := downloadMissingComponents(sdkPath, allMissingTools)
		if err != nil {
			return result, err
		} else {
			// 步骤4: 返回结果
			common.Log.Infof("[4/4] Build Tools处理完成，下载结果: %v\n", downloadResult)
		}
	}
	return result, nil
}

// downloadMissingComponents 下载缺失的Android SDK组件
// sdkPath: SDK安装路径
// missingComponents: 缺失的组件列表
// 返回: 下载结果描述和可能的错误
func downloadMissingComponents(sdkPath string, missingComponents []common.MissingComponent) (string, error) {
	if len(missingComponents) == 0 {
		return "没有缺失组件", nil
	}

	results := make([]string, 0)
	for _, component := range missingComponents {
		// ndk 28.2.13676358 需要复杂配置
		if component.Type == common.CTNDK && utils.ExtractMajorVersion(component.Version) > 25 &&
			runtime.GOOS == "darwin" {
			continue
		}
		common.Log.Infof("正在处理组件: %s-%s\n", component.Type, component.Version)
		version := component.Version

		// 获取下载信息
		downloadInfo, err := android_utils.GetDownloadInfo(component.Type, version)
		if err != nil {
			results = append(results, fmt.Sprintf("获取%s-%s下载信息失败: %v", component.Type, version, err))
			continue
		}
		if len(downloadInfo.URL) == 1 && common.CheckIsChina() {
			if common.GlobalProxyInfo.IsActive {
				utils.SetProxyEnv(common.GlobalProxyInfo.Address)
			} else {
				utils.PrintInfoAction("No mirror found and No proxy detect")
			}
		}
		downloadTask := &common.DownloadTask{
			FileName:      downloadInfo.FileName,
			DownloadPath:  sdkPath,
			DownloadUrls:  downloadInfo.URL,
			ComponentName: string(component.Type),
			Version:       utils.GetPureVersion(component.Type, version),
		}
		if err := utils.StartDownload(downloadTask); err != nil {
			return "", fmt.Errorf("download %s-%s failed: %v", component.Type, version, err)
		}

		// 确定解压目录
		var extractDir string
		var targetDirName = version
		switch component.Type {
		case common.CTBuildTools:
			extractDir = filepath.Join(sdkPath, "build-tools")
		case common.CTPlatforms:
			extractDir = filepath.Join(sdkPath, "platforms")
		case common.CTNDK:
			extractDir = filepath.Join(sdkPath, "ndk")
		case common.CTCMake:
			extractDir = filepath.Join(sdkPath, "cmake")
		default:
			results = append(results, fmt.Sprintf("不支持的组件类型: %s", component.Type))
			continue
		}
		// 解压下载的zip文件
		common.Log.Infof("开始解压组件 %s-%s 到: %s\n", component.Type, version, extractDir)
		contentDir, err := utils.UnzipTarAndEnsureDirectoryName(filepath.Join(sdkPath, downloadInfo.FileName),
			extractDir, targetDirName, true)
		if err != nil {
			results = append(results, fmt.Sprintf("解压%s-%s失败: %v", component.Type, version, err))
			continue
		}

		common.Log.Infof("组件 %s-%s 解压完成，内容目录: %s\n", component.Type, version, contentDir)
		results = append(results, fmt.Sprintf("成功下载并解压: %s-%s", component.Type, version))
		utils.PrintInstall(string(component.Type), version)
	}

	return strings.Join(results, "; "), nil
}

// checkRequirementsSatisfied 检查当前SDK是否满足指定类型的组件版本需求
// sdkPath: SDK安装路径
// componentType: 组件类型
// versions: 需要检查的版本数组
// 返回: 是否满足所有需求，以及缺失的组件列表
func checkRequirementsSatisfied(sdkPath string, componentType common.ComponentType, versions []string) (bool, []common.MissingComponent) {
	missingComponents := make([]common.MissingComponent, 0)
	allSatisfied := true

	common.Log.Infof("检查组件类型: %s，版本数: %d\n", componentType, len(versions))

	switch componentType {
	case common.CTBuildTools:
		for _, version := range versions {
			common.Log.Infof("检查build-tools版本: %s\n", version)
			buildToolsPath := filepath.Join(sdkPath, "build-tools", version)
			if _, err := os.Stat(buildToolsPath); os.IsNotExist(err) {
				common.Log.Infof("缺少build-tools版本: %s\n", version)
				missingComponents = append(missingComponents, common.MissingComponent{
					Type:    common.CTBuildTools,
					Version: version,
				})
				allSatisfied = false
			} else {
				utils.PrintInstall("Build Tools", version)
			}
		}
	case common.CTPlatforms:
		for _, version := range versions {
			// 确保版本格式正确
			platformVersion := version
			if !strings.HasPrefix(version, "android-") {
				platformVersion = "android-" + version
			}
			common.Log.Infof("检查platform版本: %s\n", platformVersion)
			platformPath := filepath.Join(sdkPath, "platforms", platformVersion)
			if _, err := os.Stat(platformPath); os.IsNotExist(err) {
				common.Log.Infof("缺少platform版本: %s\n", platformVersion)
				missingComponents = append(missingComponents, common.MissingComponent{
					Type:    common.CTPlatforms,
					Version: platformVersion,
				})
				allSatisfied = false
			} else {
				utils.PrintInstall("Platform", version)
			}
		}
	case common.CTNDK:
		for _, version := range versions {
			common.Log.Infof("检查NDK版本: %s\n", version)
			ndkPath := filepath.Join(sdkPath, "ndk", version)
			if _, err := os.Stat(ndkPath); os.IsNotExist(err) {
				common.Log.Infof("缺少NDK版本: %s\n", version)
				missingComponents = append(missingComponents, common.MissingComponent{
					Type:    common.CTNDK,
					Version: version,
				})
				allSatisfied = false
			} else {
				if common.OutputProject.Android.NDKNeedReConfig {
					common.OutputProject.Android.NDKConfigPath = ndkPath
				}
				utils.PrintInstall("NDK", version)
			}
		}
	case common.CTCMake:
		for _, version := range versions {
			common.Log.Infof("检查CMake版本: %s\n", version)
			cmakePath := filepath.Join(sdkPath, "cmake", version)
			if _, err := os.Stat(cmakePath); os.IsNotExist(err) {
				common.Log.Infof("缺少CMake版本: %s\n", version)
				missingComponents = append(missingComponents, common.MissingComponent{
					Type:    common.CTCMake,
					Version: version,
				})
				allSatisfied = false
			} else {
				utils.PrintInstall("CMake", version)
			}
		}
	default:
		common.Log.Errorf("未知的组件类型: %s\n", componentType)
		allSatisfied = false
	}

	return allSatisfied, missingComponents
}
