package android_main

import (
	"os"
	"path/filepath"
	"pi/internal/android_process/android_utils"
	"pi/internal/common"
	"pi/internal/utils"
)

func AndroidConfig(projectPath string, extraInfo map[string]string) error {
	utils.PrintSubStepInfo("Android")
	common.Log.Infof("Starting to configure Android environment: %s\n", projectPath)
	var err error
	// Detect gradle/verification-metadata.xml in root directory, rename to add .bak suffix if it exists
	if err = pureAndroidConfig(projectPath); err != nil {
		return err
	}
	if common.OutputProject.Android.NDKConfigPath != "" {
		if err = androidNDKConfig(projectPath); err != nil {
			return err
		}
	}
	utils.ConfigRepToken(projectPath)
	utils.PrintSubStepInfo("Java")
	if err = androidJavaConfig(extraInfo, projectPath); err != nil {
		return err
	}
	return nil
}

func androidJavaConfig(extraInfo map[string]string, projectPath string) error {
	var java_home = extraInfo[common.JAVA_HOME]
	java_home = filepath.ToSlash(filepath.Clean(java_home))

	os.Setenv(common.JAVA_HOME, java_home)
	var java_install = extraInfo[common.JAVA_INSTALLATIONS_PATHS]
	common.Log.Infof("java install path:%s\n", java_install)
	// Update gradle.properties file
	if err := android_utils.UpdateGradleProperties(projectPath, java_home, java_install); err != nil {
		return err
	}
	// Update .gradle/config.properties file
	if modify, err := android_utils.UpdateProjectGradleConfig(projectPath, java_home); err != nil {
		return err
	} else {
		utils.PrintConfig("Java (Android Studio)", modify)
	}
	if modify, err := android_utils.UpdateVSCodeSettings(projectPath, java_home); err != nil {
		return err
	} else {
		utils.PrintConfig("Java (VS code)", modify)
	}
	return nil
}

func androidNDKConfig(projectPath string) error {
	ndkPath := common.OutputProject.Android.NDKConfigPath
	ndkPath = filepath.ToSlash(filepath.Clean(ndkPath))

	common.Log.Infof("NDK config path:%s\n", ndkPath)

	// 更新local.properties文件中的ndk.dir配置
	if modified, err := android_utils.UpdateNDKProperties(projectPath, ndkPath); err != nil {
		return err
	} else {
		utils.PrintConfig("NDK", modified)
	}

	return nil
}

func pureAndroidConfig(projectPath string) error {
	verificationMetadataPath := filepath.Join(projectPath, "gradle", "verification-metadata.xml")
	if _, err := os.Stat(verificationMetadataPath); err == nil {
		backupPath := verificationMetadataPath + ".bak"
		if err := os.Rename(verificationMetadataPath, backupPath); err == nil {
			utils.PrintInfo("verification-metadata.xml", "renamed")
		}
	}

	// Android Home
	var android_home = common.CmdExtra[common.AndroidHome]
	android_home = filepath.Clean(android_home)

	if !utils.IsValueInEnvironmentVariable(common.AndroidHome, android_home) {
		utils.AddEnvironmentVariable(common.AndroidHome, android_home)
		utils.PrintConfig(common.AndroidHome, true)
	} else {
		utils.PrintConfig(common.AndroidHome, false)
	}
	modified, err := android_utils.UpdateSdkLocalProperties(projectPath, common.OutputProject.Android.SDKPath)
	if err != nil {
		return err
	} else {
		utils.PrintConfig(common.AndroidSdk, modified)
	}
	// Android Path  - adb
	var adb_path = common.ExtraPath[common.AndroidAdbPath]
	if !utils.IsPathInSystemPath(adb_path) {
		piPath := utils.EnsurePiPath()
		utils.EnsureWrapperScript(adb_path, piPath, "adb", true)
	} else {
		utils.PrintConfig(common.AndroidAdbPath, false)
	}
	return nil
}
