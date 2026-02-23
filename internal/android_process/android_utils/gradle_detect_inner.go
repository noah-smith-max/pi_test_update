package android_utils

import (
	"fmt"
	"path/filepath"
	"pi/internal/common"
	"pi/internal/utils"
	"regexp"
)

// 从gradle-wrapper.properties文件中提取Gradle信息
func ExtractGradleInfo(filePath string) (common.GradleInfo, error) {
	// 添加日志：开始提取Gradle信息
	common.Log.Debugf("[日志] 开始从文件 %s 提取Gradle信息\n", filePath)

	info := common.GradleInfo{}
	results := map[string]string{}
	var err error

	// 使用通用方法提取distributionUrl
	extractItems := []common.ExtractItem{
		{
			Key:      common.KeyDistributionURL,
			Patterns: []*regexp.Regexp{common.RegexDistributionURL},
		},
	}

	if results, err = utils.ExtractValuesFromFileByKeyAndPatterns(filePath, extractItems); err != nil {
		return info, err
	}

	// 获取distributionUrl
	distributionUrl, exists := results[common.KeyDistributionURL]
	if !exists || distributionUrl == "" {
		common.Log.Debugf("[日志] 在文件 %s 中未找到任何以distributionUrl开头的行\n", filePath)
		return info, fmt.Errorf("在文件 %s 中未找到 distributionUrl", filePath)
	}

	common.Log.Debugf("[日志] 提取的distributionUrl: %s\n", distributionUrl)
	info.DistributionURL = distributionUrl // 存储原始的distributionUrl
	info.DownloadURL = distributionUrl     // 存储下载URL

	// 从URL中提取版本号
	versionMatches := common.RegexGradleVersion.FindStringSubmatch(distributionUrl)
	if len(versionMatches) > 1 {
		common.Log.Debugf("[日志] 提取的Gradle版本号: %s\n", versionMatches[1])
		info.Version = versionMatches[1]
		common.Log.Debugf("[日志] 提取的Gradle版本号: %s\n", info.Version)
	} else {
		return info, fmt.Errorf("无法从URL %s 提取版本号", distributionUrl)
	}
	info.FileName = filepath.Base(distributionUrl)
	// 添加日志：提取完成
	common.Log.Debugf("[日志] Gradle信息提取完成 - 文件: %s, 版本: %s, DistributionURL: %s\n",
		filePath, info.Version, info.DistributionURL)
	return info, nil
}
