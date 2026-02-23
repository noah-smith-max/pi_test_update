package android_build_tool

import (
	"fmt"
	"os"
	"path/filepath"

	"pi/internal/android_process/android_utils"
	"pi/internal/common"
	"pi/internal/utils"
)

// DetectProjectRequirements 扫描项目文件，检测所需的build-tools和platforms版本
// rootDir: 项目根目录
// 返回: 可能的错误
func DetectProjectRequirements(rootDir string, extraInfo map[string]string) ([]*common.BuildToolRequirement, error) {
	common.Log.Infof("正在扫描项目文件，检测Android构建工具需求...\n")
	modules := make([]string, 0)
	projectVersions := make(map[string]string)
	var err error

	if modules, projectVersions, err = detectBaseInfo(rootDir); err != nil {
		return nil, err
	}
	if common.OutputProject.Android.AGPVersion == "" {
		common.OutputProject.Android.AGPVersion = android_utils.ExtractAGPVersion(rootDir, modules, projectVersions)
	}
	if common.OutputProject.Android.AGPVersion == "" {
		return nil, fmt.Errorf("could not detect AGP version")
	}
	requirementsList, err := detectModuleInfo(modules, err, rootDir, extraInfo, projectVersions)
	return requirementsList, err
}

func detectModuleInfo(modules []string, err error, rootDir string, extraInfo map[string]string, projectVersions map[string]string) ([]*common.BuildToolRequirement, error) {
	requirementsList := make([]*common.BuildToolRequirement, 0)
	if len(modules) == 0 || (len(modules) == 1 && modules[0] == "app") {
		if _, err = os.Stat(filepath.Join(rootDir, "app")); err != nil {
			if _, err = os.Stat(filepath.Join(rootDir, "src")); err == nil {
				requirements := &common.BuildToolRequirement{
					Extras: make(map[string]string),
				}
				requirements.Extras["moduleName"] = "default"
				err = extractRequire(rootDir, extraInfo, requirements, projectVersions)
				if err != nil {
					requirementsList = append(requirementsList, requirements)
				}
				return requirementsList, err
			}
		}
	}

	common.OutputProject.Android.Modules = modules

	// 为每个模块创建需求对象
	requirementsList = make([]*common.BuildToolRequirement, 0, len(modules))
	common.Log.Infof("modules %v \n", modules)
	// 遍历每个模块，分析其需求
	for index, moduleName := range modules {
		// Create新的需求对象
		requirements := &common.BuildToolRequirement{
			Extras: make(map[string]string),
		}
		// 在Extras中存储模块名称
		requirements.Extras["moduleName"] = moduleName
		// 构建模块的根目录路径
		moduleRoot := filepath.Join(rootDir, moduleName)
		requirements.SubPath = moduleRoot
		err = extractRequire(moduleRoot, extraInfo, requirements, projectVersions)
		if err == nil {
			requirementsList = append(requirementsList, requirements)
		} else {
			common.Log.Infof("模块 %s 需求检测失败: %v\n", moduleName, err)
			if len(modules) != index+1 || len(requirementsList) != 0 {
				continue
			}
			return requirementsList, err
		}

		common.Log.Infof("模块 %s 需求检测结果: buildToolsVersion=%s, platformVersion=%s\n",
			moduleName, requirements.BuildToolsVersion, requirements.PlatformVersion)
		if requirements.AGPVersion != "" && common.OutputProject.Android.AGPVersion == "" {
			common.OutputProject.Android.AGPVersion = requirements.AGPVersion
		}
		if requirements.JavaVersion != "" && common.OutputProject.Android.JavaVersion == "" {
			common.OutputProject.Android.JavaVersion = requirements.JavaVersion
		}
		requirementsList = append(requirementsList, requirements)
		if requirements.CMakeVersion == "3.18.1" {
			appendRequirements := &common.BuildToolRequirement{
				CMakeVersion: "3.22.1",
			}
			requirementsList = append(requirementsList, appendRequirements)
		}
	}

	if common.OutputProject.Android.AGPVersion == "4.2.0" {
		requirementsList = append(requirementsList, &common.BuildToolRequirement{
			BuildToolsVersion: "30.0.2",
		})
	}
	return requirementsList, nil
}

func detectBaseInfo(rootDir string) ([]string, map[string]string, error) {
	var err error
	modules := make([]string, 0)
	if modules, err = android_utils.ExtractAndroidModules(rootDir); err != nil {
		return nil, nil, err
	}
	_, projectVersions := android_utils.ParseProjectVersions(rootDir)
	return modules, projectVersions, err
}

func extractRequire(moduleRoot string, extraInfo map[string]string,
	requirements *common.BuildToolRequirement, projectVersions map[string]string) error {
	gradlePath, err := findGradleFiles(moduleRoot)
	if err != nil {
		return err
	}
	if gradlePath != "" {
		common.Log.Infof("正在分析项目: %s\n", gradlePath)
		if err := analyzeGradleFile(gradlePath, requirements, moduleRoot, extraInfo, projectVersions); err != nil {
			common.Log.Debugf("分析项目的Gradle文件失败 %s: %v\n", gradlePath, err)
			return err
		}
	}
	return nil
}

// 辅助函数：查找项目中的build.gradle文件
func findGradleFiles(appRoot string) (string, error) {
	var gradlePath string

	// 首先检查直接在模块目录下的build.gradle文件
	for _, ext := range []string{"gradle.kts", "gradle"} {
		candidate := filepath.Join(appRoot, "build."+ext)
		if _, err := os.Stat(candidate); err == nil {
			return candidate, nil
		}
	}

	// 如果直接查找失败，尝试在模块目录中递归查找
	err := filepath.Walk(appRoot, func(path string, info os.FileInfo, err error) error {
		if err != nil {
			return err
		}
		if !info.IsDir() && (info.Name() == "build.gradle" || info.Name() == "build.gradle.kts") {
			gradlePath = path
			return filepath.SkipDir // Find后停止搜索
		}
		return nil
	})
	return gradlePath, err
}

// 辅助函数：分析gradle文件，提取构建工具需求
func analyzeGradleFile(filePath string, requirements *common.BuildToolRequirement,
	moduleRoot string, extraInfo map[string]string, versions map[string]string) error {
	// Check并初始化extraInfo，避免nil map panic
	if extraInfo == nil {
		extraInfo = make(map[string]string)
	}

	content, err := os.ReadFile(filePath)
	if err != nil {
		return err
	}

	contentStr := string(content)
	moduleName := "unknown"
	if requirements.Extras != nil && requirements.Extras["moduleName"] != "" {
		moduleName = requirements.Extras["moduleName"]
	}

	common.Log.Infof("start analyze %s gradle file: %s\n", moduleName, filePath)

	// 首先检查是否是Android模块
	if !android_utils.IsAndroidModule(contentStr) {
		common.Log.Infof("module %s is not android module, skip analysis\n", moduleName)
		return fmt.Errorf("%s is not android module", moduleName)
	}
	javaVersion := utils.ExtractJavaVersion(contentStr)
	if javaVersion != "" {
		requirements.JavaVersion = javaVersion
	}
	// 使用extraInfo中的compileSdk（如果有）
	if requirements.PlatformVersion == "" && versions[string(common.CompileSdk)] != "" {
		requirements.PlatformVersion = versions[string(common.CompileSdk)]
		common.Log.Debugf("从versions中获取compileSdkVersion: %s\n", requirements.PlatformVersion)
	}
	if requirements.PlatformVersion == "" && versions["compile-sdk"] != "" {
		requirements.PlatformVersion = versions["compile-sdk"]
	}
	if requirements.PlatformVersion == "" && extraInfo[string(common.CompileSdk)] != "" {
		common.OutputProject.Android.CompileSdkFromOther = true
		requirements.PlatformVersion = extraInfo[string(common.CompileSdk)]
		common.Log.Debugf("从extraInfo中获取compileSdkVersion: %s\n", requirements.PlatformVersion)
	}
	pluginVersions := android_utils.ExtractPluginVersion(contentStr, versions)
	if requirements.PlatformVersion == "" && pluginVersions[0] != "" {
		requirements.PlatformVersion = pluginVersions[0]
	}

	if requirements.PlatformVersion == "" {
		return fmt.Errorf("compileSdkVersion not detected, cannot continue analysis\n")
	}
	if pluginVersions[1] != "" {
		requirements.BuildToolsVersion = pluginVersions[1]
	}

	requirements.BuildToolsVersion, _ = android_utils.ResolveBuildToolVersion(
		requirements.AGPVersion, requirements.BuildToolsVersion)

	hasNativeCode := extraInfo[string(common.NDKVersion)] != "" ||
		android_utils.HasNativeCode(contentStr, moduleRoot) ||
		android_utils.IsNDKRequired(contentStr)
	if hasNativeCode {
		android_utils.GetNdkVersion(contentStr, filePath,
			hasNativeCode, requirements, extraInfo)
	} else {
		common.Log.Debugf("模块 %s 未检测到native代码配置，跳过NDKVersion提取\n", moduleName)
	}
	common.Log.Infof("ndkVersion: %s \n", requirements.NDKVersion)
	return nil
}
