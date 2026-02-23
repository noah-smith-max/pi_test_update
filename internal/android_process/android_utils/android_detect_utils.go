package android_utils

import (
	"pi/internal/common"
)

// AddAndroidRequirementsToOutput 将构建工具需求添加到输出项目中
// requirementsList: 构建工具需求列表
// 返回添加的Android项目数量
func AddAndroidRequirementsToOutput(requirementsList []*common.BuildToolRequirement) int {
	for _, requiredTool := range requirementsList {
		android := common.OutputAndroidItem{}
		android.BuildToolsVersion = requiredTool.BuildToolsVersion
		android.PlatformVersion = requiredTool.PlatformVersion
		android.NDKVersion = requiredTool.NDKVersion
		android.CMakeVersion = requiredTool.CMakeVersion
		android.KotlinVersion = requiredTool.KotlinVersion
		common.OutputProject.Android.AndroidItem = append(common.OutputProject.Android.AndroidItem, android)
	}
	return len(requirementsList)
}
