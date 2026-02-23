package utils

import (
	"fmt"
	"pi/configs"
	"pi/internal/common"
	"time"
)

var intervalTime time.Time

// formatDuration formats time duration, displays as ms if less than 100ms, otherwise as s, with two decimal places
// Also updates intervalTime to current time
func formatDuration(d time.Duration) string {
	// Initialize intervalTime to current time (if not initialized)
	if intervalTime.IsZero() {
		intervalTime = time.Now()
	}

	currentInterval := time.Since(intervalTime)
	intervalTime = time.Now()

	totalTimeStr := ""
	ms := d.Milliseconds()
	if ms < 100 {
		totalTimeStr = fmt.Sprintf("%.2fms", float64(d.Microseconds())/1000)
	} else {
		totalTimeStr = fmt.Sprintf("%.2fs", d.Seconds())
	}

	intervalTimeStr := ""
	intervalMs := currentInterval.Milliseconds()
	if intervalMs < 100 {
		if !configs.OpenTime {
			return ""
		}
		intervalTimeStr = fmt.Sprintf("%.2fms", float64(currentInterval.Microseconds())/1000)
	} else {
		intervalTimeStr = fmt.Sprintf("%.2fs", currentInterval.Seconds())
	}
	if !configs.OpenTime {
		return fmt.Sprintf("(%s)", intervalTimeStr)
	}
	return fmt.Sprintf("(%s-%s)", totalTimeStr, intervalTimeStr)
}

var AllStep int = 0
var CurrentStep int = 0

var globalConfig *common.CommandLineConfig

// GetConfig 获取全局配置
func GetConfig() *common.CommandLineConfig {
	return globalConfig
}
func SetConfig(config *common.CommandLineConfig) {
	globalConfig = config
	switch config.Action {
	case common.Detect:
		AllStep = 2
	case common.Build:
		AllStep = 5
	default:
		AllStep = 4
	}
}
func PrintStepInfo(content string) {
	CurrentStep++
	if configs.OpenTime {
		fmt.Printf("[%d/%d] %s%s\n", CurrentStep, AllStep, content, formatDuration(time.Since(common.StartTime)))
	} else {
		fmt.Printf("[%d/%d] %s\n", CurrentStep, AllStep, content)
	}
}

func PrintSubStepInfo(content string) {
	if configs.OpenTime {
		fmt.Printf("➔ %s%s\n", content, formatDuration(time.Since(common.StartTime)))
	} else {
		fmt.Printf("➔ %s\n", content)
	}
}

// PrintInfo 打印带冒号对齐的信息
// leftContent: 冒号左侧的内容
// rightContent: 冒号右侧的内容
// 左侧固定25个字符宽度，冒号分隔，右侧内容对齐
func PrintInstall(name, version string) {
	PrintSpecialInfo(fmt.Sprintf("%s %s",
		name, version), "Installed")
}

func PrintJustInstall(name, version string) {
	PrintSpecialInfo(fmt.Sprintf("%s %s",
		name, version), "Just Installed")
}

func PrintConfig(name string, just bool) {
	if just {
		PrintInfo(name, "Just Configured")
	} else {
		PrintInfo(name, "Already Configured")
	}
}

func PrintInfo(leftContent, rightContent string) {
	if configs.OpenTime {
		fmt.Printf("  • %-25s: %s%s\n", leftContent, rightContent, formatDuration(time.Since(common.StartTime)))
	} else {
		fmt.Printf("  • %-25s: %s\n", leftContent, rightContent)
	}
}

func PrintHInfo(leftContent, rightContent string) {
	if configs.OpenTime {
		fmt.Printf("  %-25s: %s%s\n", leftContent, rightContent, formatDuration(time.Since(common.StartTime)))
	} else {
		fmt.Printf("  %-25s: %s\n", leftContent, rightContent)
	}
}

func PrintInfoN(content string) {
	if configs.OpenTime {
		fmt.Printf("  • %s%s \n", content, formatDuration(time.Since(common.StartTime)))
	} else {
		fmt.Printf("  • %s \n", content)
	}
}

func PrintInfoAction(content string) {
	if configs.OpenTime {
		fmt.Printf("   - %s%s \n", content, formatDuration(time.Since(common.StartTime)))
	} else {
		fmt.Printf("   - %s \n", content)
	}
}

func PrintSubInfo(content string) {
	if configs.OpenTime {
		fmt.Printf("    ○ %s%s\n", content, formatDuration(time.Since(common.StartTime)))
	} else {
		fmt.Printf("    ○ %s\n", content)
	}
}

// PrintDownloadInfo 打印下载相关信息并清理上一次打印内容
// leftContent: 冒号左侧的内容
// currentSize: 当前下载大小
// totalSize: 总大小
// speed: 下载速度
func PrintDownloadInfo(leftContent string, currentSize, totalSize, speed string) {
	if common.IsMain {
		fmt.Printf(common.ClearLine+"  • %-25s: %-20s %s\n", leftContent, currentSize+"/"+totalSize, speed)
	} else {
		msg := common.Message{
			Type:    common.MessageTypeSpPrint,
			Content: fmt.Sprintf("  • %-25s: %-20s %s\n", leftContent, currentSize+"/"+totalSize, speed),
		}
		SendProMessage(msg)
	}
}

func PrintSpecialInfo(leftContent string, rightContent string) {
	if common.IsMain {
		fmt.Printf(common.ClearLine+"  • %-25s: %s%s\n", leftContent, rightContent, formatDuration(time.Since(common.StartTime)))
	} else {
		msg := common.Message{
			Type:    common.MessageTypeSpPrint,
			Content: fmt.Sprintf("  • %-25s: %s%s\n", leftContent, rightContent, formatDuration(time.Since(common.StartTime))),
		}
		SendProMessage(msg)
	}
}
func PrintSpecialInfoN(content string) {
	if common.IsMain {
		fmt.Printf(common.ClearLine+"    %s", content)
	} else {
		msg := common.Message{
			Type:    common.MessageTypeSpPrint,
			Content: fmt.Sprintf("    %s", content),
		}
		SendProMessage(msg)
	}
}

func PrintLibInfo() {
	PrintInfo("Project Type", "Library")
}

func PrintExampleInfo(exampleDir string) {
	PrintInfo("Example Dir", exampleDir)
}
