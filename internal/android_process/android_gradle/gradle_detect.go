package android_gradle

import (
	"fmt"
	"os"
	"pi/internal/android_process/android_utils"
	"pi/internal/common"
)

func DetectGradle(rootDir string) error {
	gradleInfo := common.GradleInfo{}
	var err error
	common.Log.Infof("Scan from project...\n")
	// 固定的gradle-wrapper.properties文件路径
	propertiesPath := android_utils.GetGradleWrapperPropertiesPath(rootDir)

	// Check文件是否存在
	if _, err = os.Stat(propertiesPath); os.IsNotExist(err) {
		return fmt.Errorf("can't find gradle-wrapper.properties in %s", rootDir)
	}
	if gradleInfo, err = android_utils.ExtractGradleInfo(propertiesPath); err != nil {
		return err
	}
	common.OutputProject.Android.GradleInfo = gradleInfo
	return nil
}
