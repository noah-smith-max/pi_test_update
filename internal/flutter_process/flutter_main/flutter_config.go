package flutter_main

import (
	"path/filepath"
	"pi/internal/common"
	"pi/internal/flutter_process/flutter_utils"
	"pi/internal/utils"
)

func FlutterConfig(dir string, extraInfo map[string]string) error {
	utils.PrintSubStepInfo("Flutter")
	var err error
	updated := false
	flutterHome := common.CmdExtra[common.FlutterHomeEnv]
	//  d:\piData\flutter\3.0.0
	// 将flutterHome临时添加到Path环境变量中，放在前面以提高优先级
	common.Log.Infof("flutterHome:%s\n", flutterHome)
	if flutterHome != "" {
		// 使用filepath.Join构建路径，避免转义序列问题
		flutterBinPath := filepath.Join(flutterHome, "bin")
		// 使用utils包中的方法添加路径到PATH环境变量
		if err = utils.AddToPathEnvVariable(flutterBinPath); err != nil {
			common.Log.Errorf("添加Flutter SDK路径到PATH环境变量失败: %v\n", err)
		}
	}

	updated, err = flutter_utils.UpdateVSCodeSettings(dir, flutterHome)
	if err != nil {
		return err
	}
	utils.PrintConfig("Flutter Config(VsCode)", updated)

	// if common.CheckIsChina() {
	// 	isMirrorChanged := false

	// 	// CheckPUB_HOSTED_URL环境变量是否存在
	// 	if os.Getenv("PUB_HOSTED_URL") == "" {
	// 		// Temporarily设置环境变量（当前进程有效）
	// 		os.Setenv("PUB_HOSTED_URL", "https://pub.flutter-io.cn")
	// 		// 永久设置环境变量（重启后仍然有效）
	// 		utils.AddEnvironmentVariable("PUB_HOSTED_URL", "https://pub.flutter-io.cn")
	// 		isMirrorChanged = true
	// 	}

	// 	// CheckFLUTTER_STORAGE_BASE_URL环境变量是否存在
	// 	if os.Getenv("FLUTTER_STORAGE_BASE_URL") == "" {
	// 		// Temporarily设置环境变量（当前进程有效）
	// 		os.Setenv("FLUTTER_STORAGE_BASE_URL", "https://storage.flutter-io.cn")
	// 		// 永久设置环境变量（重启后仍然有效）
	// 		utils.AddEnvironmentVariable("FLUTTER_STORAGE_BASE_URL", "https://storage.flutter-io.cn")
	// 		isMirrorChanged = true
	// 	}
	// 	utils.PrintConfig("Flutter Rep Mirror", isMirrorChanged)
	// }

	// 为项目根目录添加flutter可运行命令，方便用户执行flutter pub get等操作
	if flutterHome != "" {
		if updated, err = flutter_utils.CreateFlutterCommand(dir, flutterHome); err != nil {
			return err
		}
		utils.PrintConfig("Flutter Command", updated)
	}
	return nil
}
