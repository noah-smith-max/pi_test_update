package android_utils

import (
	"fmt"
	"os"
	"path/filepath"
	"pi/internal/common"
	"pi/internal/utils"
	"strings"
	"time"
)

// GradleProcessor Gradle专用处理器
// type GradleProcessor struct {
// 	BaseDir string // 基础目录，默认为用户主目录
// }

// NewGradleProcessor 创建新的Gradle处理器
// func NewGradleProcessor() *GradleProcessor {
// 	// 默认使用用户主目录作为基础目录
// 	homeDir, _ := os.UserHomeDir()
// 	return &GradleProcessor{
// 		BaseDir: homeDir,
// 	}
// }

// GradleProcessLog Gradle处理日志结构体
type GradleProcessLog struct {
	FileName         string    `json:"file_name"`
	FilePath         string    `json:"file_path"`
	ExtractDir       string    `json:"extract_dir"`
	GradleVersion    string    `json:"gradle_version"`
	Success          bool      `json:"success"`
	Error            string    `json:"error,omitempty"`
	Result           string    `json:"result,omitempty"`
	Verification     string    `json:"verification,omitempty"`
	ProcessStartTime time.Time `json:"process_start_time"`
	ProcessEndTime   time.Time `json:"process_end_time"`
	ProcessDuration  float64   `json:"process_duration_seconds"`
}

// ProcessWithDistributionURL 处理Gradle下载文件，支持传入distribution URL
func ProcessWithDistributionURL(filePath string, fileName string, distributionUrl string) (string, error) {
	// 使用fileName和filePath拼接完整的文件路径
	fullFilePath := filepath.Join(filePath, fileName)

	// Create日志记录
	log := &GradleProcessLog{
		FileName:         fileName,
		FilePath:         fullFilePath,
		ProcessStartTime: time.Now(),
	}

	// 延迟保存日志
	defer func() {
		log.ProcessEndTime = time.Now()
		log.ProcessDuration = log.ProcessEndTime.Sub(log.ProcessStartTime).Seconds()
		// 保存日志到JSON文件
		_, saveErr := utils.SaveToJSONFile(log, utils.LogTypeGradleProcess)
		if saveErr != nil {
			common.Log.Warningf("警告: 保存Gradle处理日志失败: %v\n", saveErr)
		}
	}()

	// Check文件是否存在
	if _, err := os.Stat(fullFilePath); os.IsNotExist(err) {
		errorMsg := fmt.Sprintf("Gradle文件不存在: %s", fullFilePath)
		log.Success = false
		log.Error = errorMsg
		return "", fmt.Errorf("%s", errorMsg)
	}

	// Check文件扩展名是否为zip
	if !strings.EqualFold(filepath.Ext(fullFilePath), ".zip") {
		errorMsg := fmt.Sprintf("不支持的文件类型，Gradle文件应为.zip格式: %s", fullFilePath)
		log.Success = false
		log.Error = errorMsg
		return "", fmt.Errorf("%s", errorMsg)
	}

	// 获取Gradle版本
	gradleVersion := getGradleVersionDirName(fullFilePath)
	log.GradleVersion = gradleVersion

	// 构建标准的Gradle wrapper目录结构
	extractDir, err := createStandardGradleDir(fullFilePath, distributionUrl)
	log.ExtractDir = extractDir
	if err != nil {
		errorMsg := fmt.Sprintf("创建Gradle目录结构失败: %v", err)
		log.Success = false
		log.Error = errorMsg
		return "", fmt.Errorf("%s", errorMsg)
	}
	// 提取Gradle版本号并比较，小于8.0.0的版本需要特殊处理
	gradleVerNum := extractGradleVersionNumber(gradleVersion)
	if gradleVerNum != "" && utils.ConvertVersionToNumber(gradleVerNum) < 80000 {
		fileName := filepath.Base(fullFilePath)
		utils.CopyFileSi(fullFilePath, filepath.Join(extractDir, fileName))
	}
	// 使用UnzipProcessor解压文件
	extractDir, err = utils.UnzipTarAndEnsureDirectoryName(fullFilePath,
		extractDir, gradleVersion, true)
	log.ExtractDir = extractDir
	if err != nil {
		errorMsg := fmt.Sprintf("Gradle文件解压失败: %v", err)
		log.Success = false
		log.Error = errorMsg
		return "", fmt.Errorf("%s", errorMsg)
	}

	// 在extractDir目录中创建.lck和.ok文件
	utils.CreateGradleLockFiles(extractDir)

	log.Success = true
	return extractDir, nil
}

// // Supports 实现FileProcessor接口的Supports方法
// func (gp *GradleProcessor) Supports(fileType string) bool {
// 	return strings.EqualFold(fileType, "gradle") || strings.Contains(strings.ToLower(fileType), "gradle")
// }

// createStandardGradleDir 创建标准的Gradle wrapper目录结构
// 格式: .gradle/wrapper/dists/gradle-{version}-{type}/{random}/
func createStandardGradleDir(filePath string, distributionUrl string) (string, error) {
	// 获取文件名，例如: gradle-7.6.4-all.zip
	fileName := filepath.Base(filePath)
	// 获取完整目录路径，即去掉文件名
	dirPath := filepath.Dir(filePath)
	// 去除扩展名，得到: gradle-7.6.4-all
	baseName := strings.TrimSuffix(fileName, ".zip")
	hash := utils.CalculateGradleHash(distributionUrl)
	// 构建上级目录路径 (dirPath + baseName)
	parentDir := filepath.Join(dirPath, baseName)
	// Check并创建上级目录
	if err := os.MkdirAll(parentDir, 0755); err != nil {
		return "", fmt.Errorf("创建Gradle上级目录失败: %v", err)
	}
	// 构建完整的解压目录路径
	extractDir := filepath.Join(parentDir, hash)
	// 确保解压目录存在
	if err := os.MkdirAll(extractDir, 0755); err != nil {
		return "", fmt.Errorf("创建Gradle解压目录失败: %v", err)
	}

	return extractDir, nil
}

// getGradleVersionDirName 从文件路径中获取Gradle版本目录名
// 例如: gradle-7.6.4-all.zip -> gradle-7.6.4
func getGradleVersionDirName(filePath string) string {
	fileName := filepath.Base(filePath)
	// 去除扩展名
	baseName := strings.TrimSuffix(fileName, ".zip")
	// 如果文件名包含"-all"或"-bin"，则去除这些后缀
	baseName = strings.TrimSuffix(baseName, "-all")
	baseName = strings.TrimSuffix(baseName, "-bin")
	return baseName
}

// extractGradleVersionNumber 从 gradleVersion 中提取版本号
// 例如: gradle-7.6.4 -> 7.6.4, gradle-2.6 -> 2.6
func extractGradleVersionNumber(gradleVersion string) string {
	// 去掉 "gradle-" 前缀
	version := strings.TrimPrefix(gradleVersion, "gradle-")
	return version
}
