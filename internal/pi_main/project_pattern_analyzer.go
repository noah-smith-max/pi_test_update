package pi_main

import (
	"fmt"
	"os"
	"path/filepath"
	"pi/internal/common"
	"pi/internal/flutter_process/flutter_utils"
	"pi/internal/utils"
	"strings"
)

// Project detection functions have been moved to utils package
var ProjectTypes []string

// checkAndSwitchToMainDir checks if current directory is Flutter's Android directory
// and switches to parent directory if pubspec.yaml exists
func checkAndSwitchToMainDir(dir string) string {
	currentDirName := filepath.Base(dir)
	if currentDirName == common.FlutterAndroidDir {
		parentDir := filepath.Dir(dir)
		pubspecPath := filepath.Join(parentDir, common.FlutterYamlFile)
		if _, err := os.Stat(pubspecPath); err == nil {
			dir = parentDir
			utils.GetConfig().Directory = dir
		}
	}
	return dir
}

func AnalyzeProjectPattern() (*common.ProjectInfo, error) {
	dir := utils.GetConfig().Directory
	// Ensure path exists
	if _, err := os.Stat(dir); os.IsNotExist(err) {
		return nil, fmt.Errorf("Project path does not exist: %s", dir)
	}

	// Initialize result
	info := &common.ProjectInfo{
		Info:    []common.ProjectType{},
		DirInfo: make(map[common.ProjectType]string),
	}
	// var paths []string
	var isAndroidProject = false
	var androidDir string
	var isFlutterLibProject = false
	// var extraInfo map[string]string
	// Check if it's a Flutter project
	dir = checkAndSwitchToMainDir(dir)
	isFlutterProject := flutter_utils.IsFlutterProject(dir)
	if isFlutterProject {
		info.Info = append(info.Info, common.Flutter)
		isFlutterLibProject = flutter_utils.IsFlutterLibProject(dir)
		if isFlutterLibProject {
			flutterDir := flutter_utils.MelosDetect(dir)
			if flutterDir == "" {
				flutterDir = flutter_utils.FindValidFlutterDirsInSubdirs(dir)
			}
			androidDir = filepath.Join(flutterDir, common.FlutterAndroidDir)
		} else {
			androidDir = filepath.Join(dir, common.FlutterAndroidDir)
		}
		isAndroidProject = !common.IsPureFlutter && utils.IsAndroidProject(androidDir)
	} else {
		isAndroidProject = utils.IsAndroidProject(dir)
		androidDir = dir
	}
	if isAndroidProject {
		info.Info = append(info.Info, common.Android, common.Java)
	}

	common.Log.Infof("detected project types: %v\n", info.Info)

	ProjectTypes = make([]string, len(info.Info))
	for i, t := range info.Info {
		if t == common.Flutter && isFlutterLibProject {
			ProjectTypes[i] = "FlutterLib"
			continue
		}
		ProjectTypes[i] = string(t)
	}
	if len(ProjectTypes) == 0 {
		utils.PrintInfoN("No supported platform detected, please check the project directory.")
		return info, fmt.Errorf("No project pattern detected")
	}
	utils.PrintStepInfo("Environment Detection")
	utils.PrintInfo("Platform", strings.Join(ProjectTypes, ", "))
	if common.CheckIsChina() {
		utils.PrintInfo("Network", "China")
		utils.DetectProxy()
		if common.GlobalProxyInfo.IsActive {
			utils.PrintInfo("Proxy", common.GlobalProxyInfo.Address)
		}
	}

	return info, nil
}
