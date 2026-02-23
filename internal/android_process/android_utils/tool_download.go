package android_utils

import (
	"fmt"
	"pi/internal/common"
	"pi/internal/utils"
	"runtime"
	"strings"
)

// 获取下载链接的基础URL（使用国内镜像源）
const (
	// 阿里云镜像源
	BaseMirrorURL = "https://mirrors.aliyun.com/android"
	// 官方源（作为备用）
	BaseOfficialURL = "https://dl.google.com/android"
)

// DownloadInfo 表示下载信息

type DownloadInfo struct {
	URL      []string
	FileName string
}

// GetBuildToolsDownloadInfo 根据buildTools版本号获取下载信息
func GetBuildToolsDownloadInfo(version string, opSystem string) (*DownloadInfo, error) {
	common.Log.Infof("[日志] 获取build-tools版本号 %s \n", version)

	if version == "" {
		return nil, fmt.Errorf("版本号不能为空")
	}
	switch opSystem {
	case "darwin":
		opSystem = "macosx"
	case "linux":
		opSystem = "linux"
	case "windows":
		opSystem = "windows"
	default:
		return nil, fmt.Errorf("不支持的操作系统类型: %s", opSystem)
	}
	// 尝试从腾讯云镜像源实际存在的文件列表中获取下载地址
	urls, fileName := GetBuildToolsDownloadURLs(version, opSystem)
	common.Log.Infof("[日志] 获取build-tools下载地址 %s: %s \n", urls, fileName)

	return &DownloadInfo{
		URL:      urls,
		FileName: fileName,
	}, nil
}

// GetPlatformDownloadInfo 根据platform版本号获取下载信息
// version格式应为 "android-XX"，例如 "android-30"
func GetPlatformDownloadInfo(version string) (*DownloadInfo, error) {
	if version == "" {
		return nil, fmt.Errorf("版本号不能为空")
	}

	// Validate版本号格式
	if !strings.HasPrefix(version, "android-") {
		return nil, fmt.Errorf("platform版本号格式应为 'android-XX'，例如 'android-30'")
	}

	// 尝试从腾讯云镜像源实际存在的文件列表中获取下载地址
	rawUrl, fileName := GeRawPlatformDownloadURL(version)
	urls := []string{}
	if common.CheckIsChina() {
		url, _ := GetTencentPlatformDownloadURL(version)
		if url != "" {
			urls = []string{url, rawUrl}
		} else {
			urls = []string{rawUrl}
		}
	} else {
		urls = []string{rawUrl}
	}
	return &DownloadInfo{
		URL:      urls,
		FileName: fileName,
	}, nil
}

func GetNDKDownloadInfo(version string, opSystem string) (*DownloadInfo, error) {
	if version == "" {
		return nil, fmt.Errorf("版本号不能为空")
	}

	// 尝试从腾讯云镜像源实际存在的文件列表中获取下载地址
	googleUrl, fileName := GetRawNDKDownloadURL(version, opSystem)

	// 根据是否在中国返回不同的 URL 列表
	var urls []string
	if common.CheckIsChina() {
		mirrorUrl, _ := GetTencentNDKDownloadURL(version, opSystem)
		if mirrorUrl != "" {
			urls = []string{mirrorUrl, googleUrl}
		} else {
			urls = []string{googleUrl}
		}
	} else {
		// 不在中国：只返回 Google 官方 URL
		urls = []string{googleUrl}
	}

	return &DownloadInfo{
		URL:      urls,
		FileName: fileName,
	}, nil
}

// GetDownloadInfo 根据组件类型和版本号获取下载信息
func GetDownloadInfo(componentType common.ComponentType, version string) (*DownloadInfo, error) {
	goos := runtime.GOOS
	switch componentType {
	case common.CTBuildTools:
		return GetBuildToolsDownloadInfo(version, goos)
	case common.CTPlatforms:
		return GetPlatformDownloadInfo(version)
	case common.CTNDK:
		return GetNDKDownloadInfo(version, goos)
	case common.CTCMake:
		return GetCMakeDownloadInfo(version, goos)
	default:
		return nil, fmt.Errorf("不支持的组件类型: %s", componentType)
	}
}

func GetCMakeDownloadInfo(version, opSystem string) (*DownloadInfo, error) {
	if version == "" {
		return nil, fmt.Errorf("版本号不能为空")
	}

	// 使用工具函数获取 CMake 下载地址
	cmakeRawURL, err := utils.GetCMakeDownloadURLs(version, opSystem)
	if err != nil {
		return nil, err
	}
	fileName := fmt.Sprintf("cmake-%s-%s.zip", version, opSystem)
	// 根据是否在中国返回不同的 URL 列表
	var urls []string
	if common.CheckIsChina() {
		// 在中国：先添加腾讯云镜像 URL，然后添加其他 URL
		tencentUrl := GetTencentCMakeDownloadURL(cmakeRawURL)
		urls = append([]string{tencentUrl}, cmakeRawURL)
	} else {
		// 不在中国：直接使用工具函数返回的 URL
		urls = []string{cmakeRawURL}
	}

	return &DownloadInfo{
		URL:      urls,
		FileName: fileName,
	}, nil
}
