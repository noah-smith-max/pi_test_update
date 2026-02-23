package flutter_main

import (
	"fmt"
	"path/filepath"
	"pi/internal/android_process/android_utils"
	"pi/internal/common"
	"pi/internal/utils"
)

// BuildFlutterApp 构建Flutter应用
// projectPath: Flutter项目的根目录
// isAndroid: 是否为Android项目
// 返回: 构建结果和可能的错误
func BuildFlutterApp(projectPath string, isAndroid bool) (string, error) {
	common.Log.Infof("开始构建Flutter应用: %s\n", projectPath)

	// 根据项目类型执行相应的构建命令
	if isAndroid {
		result, err := runFlutterBuildApk(projectPath)
		if err != nil {
			return "", err
		}
		return result, nil
	}

	// 这里可以扩展支持其他平台类型
	common.Log.Infof("未检测到Android项目配置，无法确定构建目标\n")
	return "", nil
}

// runFlutterBuildApk 运行 flutter build apk 命令
func runFlutterBuildApk(projectPath string) (string, error) {
	result := ""
	var absPath string
	err := error(nil)
	// HandleprojectPath为"."的情况，转换为绝对路径
	if projectPath == "." {
		absPath, err = filepath.Abs(".")
		if err != nil {
			return "", fmt.Errorf("无法获取当前目录的绝对路径: %v", err)
		}
		projectPath = absPath
	}

	// 根据操作系统类型选择flutter命令
	flutterCmd := "flutter"
	if utils.GetSystemType() == utils.Windows {
		flutterHome := common.CmdExtra[common.FlutterHomeEnv]
		flutterCmd = filepath.Join(flutterHome, "bin", "flutter.bat")
	}

	// 在中国且开了代理的情况下，为当前命令设置git代理环境变量
	proxyEnv := make(map[string]string)
	if common.CheckIsChina() && common.GlobalProxyInfo.IsActive && common.GlobalProxyInfo.Address != "" {
		common.Log.Infof("为当前命令设置git代理: %s\n", common.GlobalProxyInfo.Address)
		proxyEnv["GIT_HTTP_PROXY"] = common.GlobalProxyInfo.Address
		proxyEnv["GIT_HTTPS_PROXY"] = common.GlobalProxyInfo.Address
		proxyEnv["HTTP_PROXY"] = common.GlobalProxyInfo.Address
		proxyEnv["HTTPS_PROXY"] = common.GlobalProxyInfo.Address
		utils.PrintInfo("Proxy", common.GlobalProxyInfo.Address)
	}

	if common.IsPureFlutter {
		common.Log.Infof("运行 flutter pub get 获取依赖: %s\n", projectPath)
		result, err = utils.ExecuteCommandWithRealtimeOutputWithEnv(flutterCmd,
			[]string{"pub", "get"}, projectPath, proxyEnv)
		fmt.Printf("\r\x1B[K")
		if err == nil {
			utils.PrintInfo("Flutter pub get", "Success")
		} else {
			fmt.Print(result)
		}
	} else {
		result, err = utils.ExecuteCommandWithRealtimeOutputWithEnv(flutterCmd,
			[]string{"build", "apk", "--debug"}, projectPath, proxyEnv)
		android_utils.HandleBuildResult(result, err, projectPath, common.FlutterAndAndroid)
	}

	// Handle构建结果

	return result, err
}

func RunVersion(name string) (string, error) {
	// 打印版本信息标题
	common.Log.Infof("=== %s Version 输出 ===\n", name)

	// 使用通用的实时命令执行方法
	result, err := utils.ExecuteCommandWithRealtimeOutput(name, []string{"--version"}, ".")

	// Check命令执行是否成功
	if err != nil {
		common.Log.Errorf("%s -version 执行失败: %v\n", name, err)
		return result, err
	}

	return result, nil
}
