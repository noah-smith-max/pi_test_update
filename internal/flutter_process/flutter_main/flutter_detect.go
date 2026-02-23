package flutter_main

import (
	"errors"
	"os"
	"path/filepath"
	"pi/internal/android_process/android_utils"
	"pi/internal/common"
	"pi/internal/flutter_process/flutter_utils"
	"pi/internal/utils"
	"strings"
)

func FlutterDetect(rootDir string) (*common.ProcessResult, error) {
	utils.PrintSubStepInfo("Flutter")
	common.OutputProject.Flutter.IsLibrary = flutter_utils.IsFlutterLibProject(rootDir)
	if common.OutputProject.Flutter.IsLibrary {
		utils.PrintLibInfo()
		flutterDir := flutter_utils.MelosDetect(rootDir)
		if flutterDir == "" {
			flutterDir = flutter_utils.FindValidFlutterDirsInSubdirs(rootDir)
		}
		if flutterDir == "" {
			common.Log.Errorf("could not find valid flutter project dir in %s\n", rootDir)
			return nil, errors.New("could not find valid flutter project dir")
		}
		common.OutputProject.Flutter.Dir = flutterDir
		utils.PrintExampleInfo(flutterDir)
	} else {
		common.OutputProject.Flutter.Dir = rootDir
	}
	common.OutputProject.Flutter.AndroidDir = filepath.Join(common.OutputProject.Flutter.Dir, "android")

	dartInfo, err := flutter_utils.DetectDartInfo()
	result := &common.ProcessResult{
		Paths:     []string{},
		ExtraInfo: make(map[string]string),
	}
	if err != nil {
		return result, err
	}
	flutterDectectResult := common.FlutterDectectResult{
		FlutterVersion: "",
		ProcessResult:  "ok",
	}
	flutterVersion := flutter_utils.GetFlutterVersionByEnv(dartInfo.DartVersion)
	if flutter_utils.CompareVersions(dartInfo.FlutterVersion, flutterVersion) > 0 {
		flutterVersion = dartInfo.FlutterVersion
	}
	// 从pubspec.lock中读取Flutter版本
	lockFlutterVersion := flutter_utils.ExtractFlutterVersionFromLock(common.OutputProject.Flutter.Dir)
	common.OutputProject.Flutter.NeedCheck = true
	if lockFlutterVersion != "" {
		common.Log.Infof("从pubspec.lock中读取到Flutter版本: %s\n", lockFlutterVersion)
		// 比较两个版本，采用较高的版本
		if flutter_utils.CompareVersions(lockFlutterVersion, flutterVersion) > 0 {
			common.Log.Infof("pubspec.lock中的Flutter版本(%s)高于环境推断版本(%s)，采用pubspec.lock版本\n", lockFlutterVersion, flutterVersion)
			flutterVersion = lockFlutterVersion
		} else {
			common.Log.Infof("环境推断的Flutter版本(%s)高于或等于pubspec.lock版本(%s)，采用环境推断版本\n", flutterVersion, lockFlutterVersion)
		}
	} else {
		// 提取Gradle版本号
		propertiesPath := android_utils.GetGradleWrapperPropertiesPath(common.OutputProject.Flutter.AndroidDir)
		gradleInfo := common.GradleInfo{}
		// Check文件是否存在
		if _, err = os.Stat(propertiesPath); err == nil {
			if gradleInfo, err = android_utils.ExtractGradleInfo(propertiesPath); err == nil {
				gradleVersion := gradleInfo.Version
				gradleFlutterVersion := flutter_utils.GetFlutterVersionByAndroidGradleVersion(gradleVersion)
				if flutter_utils.CompareVersions(gradleFlutterVersion, flutterVersion) > 0 {
					common.Log.Infof("Gradle中指定的Flutter版本(%s)高于环境推断版本(%s)，采用Gradle版本\n", gradleFlutterVersion, flutterVersion)
					flutterVersion = gradleFlutterVersion
				}
			}
		}
	}

	// 预处理flutterVersion，3.18改为3.19.0
	if strings.HasPrefix(flutterVersion, "3.18") {
		flutterVersion = "3.19.0"
	}

	common.OutputProject.Flutter.FlutterVersion = flutterVersion
	if flutterVersion == "" {
		common.Log.Infof("未检测到Flutter项目配置。\n")
		return result, nil
	}
	utils.PrintInfo("Flutter", flutterVersion)
	flutterDectectResult.FlutterVersion = flutterVersion
	flutterDectectResult.ProcessResult = "ok"
	compileSdk, ndkVersion := GetCompileSdkAndNdkByFlutterVersion(
		flutter_utils.ConvertStringVersionToNumber(flutterVersion))
	filePath, err := utils.SaveToJSONFile(flutterDectectResult, utils.LogTypeFlutterAnalysis)
	if err != nil {
		common.Log.Debugf("保存Flutter分析结果失败: %v\n", err)
	} else {
		common.Log.Infof("Flutter分析结果已保存到: %s\n", filePath)
	}

	// // Parsepubspec.yaml，查找相关的Android项目路径
	// androidProjectPaths, err := findAndroidProjectsFromPubspec(rootDir)
	// if err != nil {
	// 	common.Log.Debugf("解析pubspec.yaml中的Android项目路径失败: %v\n", err)
	// } else if len(androidProjectPaths) > 0 {
	// 	// 将找到的Android项目路径存储在ExtraInfo中，使用分号分隔
	// 	result.ExtraInfo["androidProjectPaths"] = strings.Join(androidProjectPaths, ";")
	// 	common.Log.Infof("从pubspec.yaml中找到Android项目路径: %v\n", androidProjectPaths)
	// }
	result.Result = "ok"
	result.ExtraInfo[string(common.FlutterVersion)] = flutterVersion
	result.ExtraInfo[string(common.CompileSdk)] = compileSdk
	result.ExtraInfo[string(common.NDKVersion)] = ndkVersion
	return result, nil
}
