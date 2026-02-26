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
	if dartInfo.DartVersion == "" {
		return result, errors.New("could not found require dart version")
	}
	flutterVersion := flutter_utils.GetFlutterVersionByEnv(dartInfo.DartVersion)
	if dartInfo.FlutterVersion != "" && flutter_utils.CompareVersions(dartInfo.FlutterVersion, flutterVersion) > 0 {
		flutterVersion = dartInfo.FlutterVersion
	}
	lockFlutterVersion := flutter_utils.ExtractFlutterVersionFromLock(common.OutputProject.Flutter.Dir)
	common.OutputProject.Flutter.NeedCheck = true
	if lockFlutterVersion != "" {
		if flutter_utils.CompareVersions(lockFlutterVersion, flutterVersion) > 0 {
			flutterVersion = lockFlutterVersion
		}
	} else {
		propertiesPath := android_utils.GetGradleWrapperPropertiesPath(common.OutputProject.Flutter.AndroidDir)
		gradleInfo := common.GradleInfo{}
		if _, err = os.Stat(propertiesPath); err == nil {
			if gradleInfo, err = android_utils.ExtractGradleInfo(propertiesPath); err == nil {
				gradleVersion := gradleInfo.Version
				gradleFlutterVersion := flutter_utils.GetFlutterVersionByAndroidGradleVersion(gradleVersion)
				if flutter_utils.CompareVersions(gradleFlutterVersion, flutterVersion) > 0 {
					flutterVersion = gradleFlutterVersion
				}
			}
		}
	}

	if strings.HasPrefix(flutterVersion, "3.18") {
		flutterVersion = "3.19.0"
	}

	common.OutputProject.Flutter.FlutterVersion = flutterVersion
	if flutterVersion == "" {
		common.Log.Infof("could not detect flutter version\n")
		return result, nil
	}
	utils.PrintInfo("Flutter", flutterVersion)
	flutterDectectResult.FlutterVersion = flutterVersion
	flutterDectectResult.ProcessResult = "ok"
	compileSdk, ndkVersion := GetCompileSdkAndNdkByFlutterVersion(
		flutter_utils.ConvertStringVersionToNumber(flutterVersion))
	filePath, err := utils.SaveToJSONFile(flutterDectectResult, utils.LogTypeFlutterAnalysis)
	if err != nil {
		common.Log.Debugf("save flutter analysis result failed: %v\n", err)
	} else {
		common.Log.Infof("save flutter analysis result to: %s\n", filePath)
	}
	result.Result = "ok"
	result.ExtraInfo[string(common.FlutterVersion)] = flutterVersion
	result.ExtraInfo[string(common.CompileSdk)] = compileSdk
	result.ExtraInfo[string(common.NDKVersion)] = ndkVersion
	return result, nil
}
