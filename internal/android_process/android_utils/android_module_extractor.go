package android_utils

import (
	"os"
	"pi/internal/common"
	"pi/internal/utils"
	"regexp"
	"strings"
)

// ExtractAndroidModules 从Android项目的settings文件中提取模块名称
// rootDir: 项目根目录
// 返回提取的模块列表和可能的错误
func ExtractAndroidModules(rootDir string) ([]string, error) {
	// 尝试查找settings.gradle或settings.gradle.kts文件
	settingsPath := utils.FindExistingFile(rootDir,
		[]string{common.SettingsGradleKtsFile, common.SettingsGradleFile})
	if settingsPath == "" {
		common.Log.Warningf("未找到settings.gradle或settings.gradle.kts文件，将使用默认app模块\n")
		return []string{common.DefaultAndroidModule}, nil // 默认返回app模块
	}

	common.Log.Debugf("正在读取设置文件: %s\n", settingsPath)
	content, err := os.ReadFile(settingsPath)
	if err != nil {
		common.Log.Infof("读取settings文件失败: %v\n", err)
		return []string{common.DefaultAndroidModule}, err // 失败时返回默认app模块
	}

	return ExtractModulesFromContent(string(content)), nil
}

// ExtractModulesFromContent 从settings文件内容中提取模块名称
// content: settings文件的内容
// 返回提取的模块列表
func ExtractModulesFromContent(content string) []string {
	modules := make([]string, 0)
	modulesSet := make(map[string]bool) // 用于快速检查模块是否已存在

	// 定义正则表达式，匹配各种形式的include语句
	// 1. include ':module1', ':module2' (Groovy DSL，无括号)
	// 2. include(':module1', ':module2') (Groovy DSL，有括号)
	// 3. include 'module1', 'module2' (Groovy DSL，无括号，无冒号)
	// 4. include('module1', 'module2') (Groovy DSL，有括号，无冒号)
	// 5. include("module1", "module2") (Kotlin DSL)
	// 6. 多行的include语句
	includeRegex := regexp.MustCompile(`(?i)\binclude\b\s*(?:\(([\s\S]*?)\)|([^\n;]+))`)

	// 匹配模块名的正则表达式
	// 1. ':module' 格式
	// 2. 'module' 格式
	// 3. "module" 格式
	// 4. 'module:submodule' 格式（嵌套模块）
	// 5. "module:submodule" 格式（嵌套模块）
	moduleRegex := regexp.MustCompile(`(?:'([^']+)'|"([^"]+)")|(?::([\w-:]+))`)

	// 过滤函数：检查字符串是否包含正则表达式元字符
	isValidModule := func(moduleName string) bool {
		// 排除明显是正则表达式模式的模块名
		regexPatternIndicators := []string{"\\.", ".*", ".+", "?", "^", "$", "[", "|", "]", "{", "}"}
		for _, indicator := range regexPatternIndicators {
			if strings.Contains(moduleName, indicator) {
				return false
			}
		}
		// 排除包含星号的模块名，但允许在正常模块路径中的字符
		if strings.Contains(moduleName, "*") && !strings.Contains(moduleName, ":*") {
			return false
		}
		return true
	}

	// Handle所有include语句
	includeMatches := includeRegex.FindAllStringSubmatch(content, -1)
	for _, includeMatch := range includeMatches {
		// SkipincludeBuild语句
		if strings.Contains(strings.ToLower(includeMatch[0]), "includebuild") {
			continue
		}

		// 提取include语句中的内容
		var includeContent string
		if includeMatch[1] != "" {
			// 有括号的情况: include('module1', 'module2')
			includeContent = includeMatch[1]
		} else if includeMatch[2] != "" {
			// 无括号的情况: include 'module1', 'module2'
			includeContent = includeMatch[2]
		} else {
			continue
		}

		// 提取模块名
		moduleMatches := moduleRegex.FindAllStringSubmatch(includeContent, -1)
		for _, match := range moduleMatches {
			var modulePath string
			if match[1] != "" {
				// 单引号包围的模块名: 'module' 或 'module:submodule'
				modulePath = match[1]
			} else if match[2] != "" {
				// 双引号包围的模块名: "module" 或 "module:submodule"
				modulePath = match[2]
			} else if match[3] != "" {
				// 冒号开头的模块名: :module 或 :module:submodule
				modulePath = match[3]
			} else {
				continue
			}

			// Handle模块路径
			processedModule := ProcessModulePath(modulePath)
			if !modulesSet[processedModule] && isValidModule(processedModule) {
				modules = append(modules, processedModule)
				modulesSet[processedModule] = true
			}
		}
	}
	// 如果没有找到任何模块，返回默认的app模块
	if len(modules) == 0 {
		return []string{common.DefaultAndroidModule}
	}

	return modules
}

// ProcessModulePath 处理模块路径，将冒号分隔的路径转换为适合文件系统的路径
// modulePath: 模块路径
// 返回处理后的路径
func ProcessModulePath(modulePath string) string {
	// 去除前导冒号
	modulePath = strings.TrimPrefix(modulePath, ":")
	// 将冒号替换为文件系统分隔符
	modulePath = strings.ReplaceAll(modulePath, ":", string(os.PathSeparator))
	return modulePath
}
