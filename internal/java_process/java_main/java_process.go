package java_main

import (
	"fmt"
	"pi/internal/common"
	"pi/internal/utils"
)

var NeedGradleConf bool

// JavaProcess processes Java project, accepts root directory as input, returns processing result
func ProcessJava(rootDir string) (*common.ProcessResult, error) {
	common.Log.Infof("[Log] Starting to process Java project: %s\n", rootDir)
	utils.PrintSubStepInfo("Java")
	if utils.GetConfig().TestMode {
		// Set up symlinks in test mode
		common.Log.Infof("Test mode: Setting up download content symlinks...\n")
		if err := utils.SetupTestModeSymlinks(
			"java" + "\\jdk-" + JavaInfo.Version); err != nil {
			common.Log.Errorf("Failed to set up symlinks: %v\n", err)
		}
		if utils.GetConfig().TestModeConfig.TestStep == 0 {
			return &common.ProcessResult{
				Result: "ok",
				ExtraInfo: map[string]string{
					"javaVersion": JavaInfo.Version,
				},
			}, nil
		}
	}

	// Check if Java version needs to be installed or configured
	common.Log.Infof("[check java conf]\n")

	// Check Java installation status
	statusResult, err := CheckJavaInstallation(JavaInfo.Version, rootDir)
	NeedGradleConf = statusResult.NeedGradleCof
	if err != nil {
		common.Log.Debugf("check java conf fail: %v\n", err)
	}
	// If Java needs to be configured
	if !statusResult.IsConfigured {
		javaPath, err := DownloadJava(JavaInfo.Version)
		if err != nil {
			common.Log.Errorf("download java failed: %v\n", err)
			return nil, err
		}
		utils.AddJavaHomeToCmdExtra(javaPath)
		utils.PrintInstall("JDK", JavaInfo.Version)
	} else {
		utils.PrintInstall("JDK", JavaInfo.Version)
	}
	if JavaInfo.SubVersion != "" {
		statusResult, err = CheckJavaInstallation(JavaInfo.SubVersion, rootDir)
		NeedGradleConf = statusResult.NeedGradleCof
		if err != nil {
			common.Log.Debugf("check java conf fail: %v\n", err)
		}
		// If Java needs to be configured
		if !statusResult.IsConfigured {
			javaPath, err := DownloadJava(JavaInfo.SubVersion)
			if err != nil {
				common.Log.Errorf("download java failed: %v\n", err)
				return nil, err
			}
			installPath := fmt.Sprintf("%s,%s", common.CmdExtra[common.JAVA_HOME], javaPath)
			utils.AddHomeToCmdExtra(common.JAVA_INSTALLATIONS_PATHS, installPath)
		} else {
			installPath := fmt.Sprintf("%s,%s", common.CmdExtra[common.JAVA_HOME], statusResult.JavaHome)
			utils.AddHomeToCmdExtra(common.JAVA_INSTALLATIONS_PATHS, installPath)
		}
	}

	// Return processing result, containing core file path as input for next class
	result := &common.ProcessResult{
		Type:   common.Other,
		Result: JavaInfo.CoreFilePath,
		Paths:  []string{statusResult.NeededJavaBinPath},
	}
	return result, nil
}
