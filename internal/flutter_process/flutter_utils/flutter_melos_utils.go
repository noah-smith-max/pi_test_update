package flutter_utils

import (
	"os"
	"path/filepath"
	"pi/internal/common"
	"strings"
)

// IsMelosProject 检测项目是否使用melos
// 检测标准：项目根目录下存在melos.yaml文件
func IsMelosProject(projectPath string) bool {
	melosYamlPath := filepath.Join(projectPath, "melos.yaml")
	if _, err := os.Stat(melosYamlPath); os.IsNotExist(err) {
		return false
	}
	return true
}

// ExtractMelosVersion 从pubspec.yaml文件中提取melos版本号
// 返回melos版本字符串，如果提取失败则返回空字符串
func ExtractMelosVersion(projectPath string) string {
	pubspecPath := filepath.Join(projectPath, "pubspec.yaml")
	if _, err := os.Stat(pubspecPath); os.IsNotExist(err) {
		return ""
	}

	content, err := os.ReadFile(pubspecPath)
	if err != nil {
		common.Log.Errorf("读取pubspec.yaml文件失败: %v\n", err)
		return ""
	}

	lines := strings.Split(string(content), "\n")
	inDevDependenciesBlock := false

	for _, line := range lines {
		trimmedLine := strings.TrimSpace(line)

		// 检测是否进入dev_dependencies块
		if trimmedLine == "dev_dependencies:" {
			inDevDependenciesBlock = true
			continue
		}

		// 如果在dev_dependencies块内，查找melos行
		if inDevDependenciesBlock && strings.HasPrefix(trimmedLine, "melos:") {
			// 提取melos版本号
			parts := strings.SplitN(trimmedLine, ":", 2)
			if len(parts) >= 2 {
				version := strings.Trim(strings.TrimSpace(parts[1]), "\"'")
				if version != "" {
					// 移除^前缀
					version = strings.TrimPrefix(version, "^")
					return version
				}
			}
		}

		// 如果遇到非缩进行，认为dev_dependencies块结束
		if inDevDependenciesBlock && trimmedLine != "" && !strings.HasPrefix(line, " ") && !strings.HasPrefix(line, "\t") {
			break
		}
	}

	return ""
}

// FindFlutterDirsFromMelos 从melos配置中查找可编译的flutter目录
// 返回flutter目录列表，如果查找失败则返回空列表
func FindFlutterDirsFromMelos(projectPath string) []string {
	melosYamlPath := filepath.Join(projectPath, "melos.yaml")
	if _, err := os.Stat(melosYamlPath); os.IsNotExist(err) {
		return []string{}
	}

	content, err := os.ReadFile(melosYamlPath)
	if err != nil {
		common.Log.Errorf("读取melos.yaml文件失败: %v\n", err)
		return []string{}
	}

	lines := strings.Split(string(content), "\n")
	var flutterDirs []string
	flutterDirsMap := make(map[string]bool)
	inScriptsSection := false
	currentScriptName := ""
	currentScriptRun := ""
	currentScriptIndent := 0

	for i, line := range lines {
		trimmedLine := strings.TrimSpace(line)

		// 检测是否进入scripts块
		if trimmedLine == "scripts:" {
			inScriptsSection = true
			continue
		}

		// 如果在scripts块内，查找build开头的任务
		if inScriptsSection {
			// 检测是否是脚本任务（以冒号结尾，且不是run:或exec:等）
			if strings.HasSuffix(trimmedLine, ":") && !strings.HasPrefix(trimmedLine, "run:") && !strings.HasPrefix(trimmedLine, "exec:") && !strings.HasPrefix(trimmedLine, "env:") && !strings.HasPrefix(trimmedLine, "description:") && !strings.HasPrefix(trimmedLine, "name:") && !strings.HasPrefix(trimmedLine, "packageFilters:") {
				// Check是否是build开头的任务
				if strings.HasPrefix(trimmedLine, "build:") {
					currentScriptName = strings.TrimSuffix(trimmedLine, ":")
					currentScriptRun = ""
					// 记录缩进级别
					currentScriptIndent = len(line) - len(strings.TrimLeft(line, " \t"))
				} else {
					// 不是build任务，重置
					currentScriptName = ""
					currentScriptRun = ""
				}
			}

			// 检测是否是run命令
			if strings.HasPrefix(trimmedLine, "run:") && currentScriptName != "" {
				// 收集run命令的多行内容
				runContent := strings.TrimSpace(strings.TrimPrefix(trimmedLine, "run:"))
				if runContent != "" {
					currentScriptRun += runContent + "\n"
				}
				// 继续读取后续行，直到遇到相同或更小的缩进级别
				for j := i + 1; j < len(lines); j++ {
					nextLine := lines[j]
					nextLineTrimmed := strings.TrimSpace(nextLine)
					if nextLineTrimmed == "" {
						currentScriptRun += "\n"
						continue
					}
					nextIndent := len(nextLine) - len(strings.TrimLeft(nextLine, " \t"))
					if nextIndent <= currentScriptIndent {
						break
					}
					currentScriptRun += nextLine + "\n"
				}

				// 从run命令中提取cd命令
				cdDir := extractDirFromCdCommand(currentScriptRun)
				if cdDir != "" {
					flutterDirPath := filepath.Join(projectPath, cdDir)
					// Check该目录是否存在且包含pubspec.yaml
					pubspecPath := filepath.Join(flutterDirPath, "pubspec.yaml")
					if _, err := os.Stat(pubspecPath); !os.IsNotExist(err) {
						// 去重
						if !flutterDirsMap[flutterDirPath] {
							flutterDirsMap[flutterDirPath] = true
							flutterDirs = append(flutterDirs, flutterDirPath)
							common.Log.Infof("从build任务找到可编译的flutter目录: %s\n", flutterDirPath)
						}
					}
				}

				// 重置
				currentScriptName = ""
				currentScriptRun = ""
			}
		}

		// 如果遇到非缩进行，认为scripts块结束
		if inScriptsSection && trimmedLine != "" && !strings.HasPrefix(line, " ") && !strings.HasPrefix(line, "\t") {
			if trimmedLine == "scripts:" {
				continue
			}
			inScriptsSection = false
		}
	}

	return flutterDirs
}

// extractDirFromCdCommand 从cd命令中提取目录名
// 支持格式：cd example_flutter_app
// 返回目录名，如果提取失败则返回空字符串
func extractDirFromCdCommand(runContent string) string {
	lines := strings.Split(runContent, "\n")
	for _, line := range lines {
		trimmedLine := strings.TrimSpace(line)
		// 查找cd命令
		if strings.HasPrefix(trimmedLine, "cd ") {
			// 提取目录名
			dirName := strings.TrimSpace(strings.TrimPrefix(trimmedLine, "cd "))
			// 移除可能的引号
			dirName = strings.Trim(dirName, "\"'")
			if dirName != "" {
				return dirName
			}
		}
	}
	return ""
}

// FindValidFlutterDirsInSubdirs 扫描root文件夹的二级目录，查找有效的flutter项目
// 扫描root文件夹下的所有一级子目录，然后在每个一级子目录下查找二级子目录
// 对每个二级子目录使用IsValidFlutterDir检测是否是有效的flutter项目
// 返回所有有效的flutter项目目录完整路径列表
func FindValidFlutterDirsInSubdirs(rootDir string) string {
	// 读取root文件夹下的一级子目录
	entries, err := os.ReadDir(rootDir)
	if err != nil {
		common.Log.Errorf("读取root文件夹失败: %v\n", err)
		return ""
	}

	// 遍历每个一级子目录
	for _, entry := range entries {
		if !entry.IsDir() {
			continue
		}
		// 构建一级子目录路径
		firstLevelDir := filepath.Join(rootDir, entry.Name())

		if IsValidFlutterDir(firstLevelDir) {
			return firstLevelDir
		}
		secondLevelEntries, err := os.ReadDir(firstLevelDir)
		if err != nil {
			common.Log.Warningf("读取examples目录 %s 失败: %v\n", firstLevelDir, err)
			continue
		}
		for _, secondEntry := range secondLevelEntries {
			if !secondEntry.IsDir() {
				continue
			}
			// 构建二级子目录路径
			secondLevelDir := filepath.Join(firstLevelDir, secondEntry.Name())
			if IsValidFlutterDir(secondLevelDir) {
				return secondLevelDir
			}
			if strings.ToLower(secondEntry.Name()) == "example" {
				exampleDir := filepath.Join(firstLevelDir, secondEntry.Name())
				if IsValidFlutterDir(exampleDir) {
					return exampleDir
				}
			}
		}

	}

	return ""
}

// IsValidFlutterDir 检测目录是否是有效的flutter目录
// 有效标准：包含android文件夹和pubspec.yaml文件
// 返回true表示是有效的flutter目录，false表示不是
func IsValidFlutterDir(dir string) bool {
	// 检测是否是有效的flutter目录：包含android文件夹和pubspec.yaml文件
	androidDir := filepath.Join(dir, "android")
	pubspecPath := filepath.Join(dir, "pubspec.yaml")
	androidExists := false
	pubspecExists := false

	if _, err := os.Stat(androidDir); !os.IsNotExist(err) {
		androidExists = true
	}

	if _, err := os.Stat(pubspecPath); !os.IsNotExist(err) {
		pubspecExists = true
	}

	return androidExists && pubspecExists
}

func MelosDetect(rootDir string) string {
	isMelosProject := IsMelosProject(rootDir)
	if isMelosProject {
		melosVersion := ExtractMelosVersion(rootDir)
		//utils.PrintInfo("Melos", melosVersion)
		common.OutputProject.Flutter.MelosVersion = melosVersion
		exampleDirs := FindFlutterDirsFromMelos(rootDir)
		if len(exampleDirs) > 0 {
			for _, dir := range exampleDirs {
				if IsValidFlutterDir(dir) {
					common.Log.Infof("找到有效的flutter目录: %s\n", dir)
					return dir
				} else {
					common.Log.Warningf("目录 %s 不是有效的flutter目录\n", dir)
				}
			}
		}
	}
	return ""
}
