package android_utils

import (
	"fmt"
	"strings"

	"pi/internal/common"
	"pi/internal/utils"
)

// HandleBuildResult 处理构建结果，包括打印成功信息和查找APK/AAR文件
func HandleBuildResult(result string, err error, projectPath string, buildType common.AndroidBuildType) {
	// Check输出中是否包含成功构建的信息
	if strings.Contains(result, "BUILD SUCCESSFUL") || err == nil {
		// 在打印状态前清除当前行
		// 查找结尾是.apk的文件，只在指定的相对目录下搜索
		aarPath := ""
		apkPaths := []string{}
		switch buildType {
		case common.Normal:
			apkPaths = utils.GetApkFile(projectPath)
			if len(apkPaths) == 0 {
				aarPath = utils.GetARRFile(projectPath)
			}
		case common.FlutterAndAndroid:
			apkPaths = utils.GetFlutterApkFile(projectPath)
		}

		fmt.Printf("\r\x1B[K")
		if len(apkPaths) == 0 && aarPath == "" {
			utils.PrintInfo("Gradle Build", "Success")
		} else if len(apkPaths) > 0 {
			for _, apkPath := range apkPaths {
				utils.PrintInfo("APK File", apkPath)
			}
		} else {
			utils.PrintInfo("AAR File", aarPath)
		}
		common.Log.Infof("Android APK构建成功\n")
	} else {
		fmt.Printf("\r\x1B[K")
		// 直接打印原始结果，保留所有颜色控制码
		fmt.Print(result)
		common.Log.Warningf("构建命令执行完成，但未检测到明确的成功消息\n")
	}
}
