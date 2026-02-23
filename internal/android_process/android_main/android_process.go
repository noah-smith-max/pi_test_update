package android_main

import (
	"pi/internal/android_process/android_build_tool"
	"pi/internal/android_process/android_gradle"
	"pi/internal/android_process/android_pure_sdk"
	"pi/internal/common"
	"pi/internal/utils"
)

func AndroidProcess(dir string, extraInfo map[string]string) (*common.ProcessResult, error) {
	gradleResult := &common.ProcessResult{}
	sdkResult := &common.ProcessResult{}
	buildToolResult := &common.ProcessResult{}
	var err error

	common.Log.Infof("[ process Android]\n")
	utils.PrintSubStepInfo("Android")
	if gradleResult, err = android_gradle.GradleProcess(dir); err != nil {
		common.Log.Infof("gradle process fail: %v\n", err)
		return nil, err
	} else {
		extraInfo[common.GradleVersionKey] = gradleResult.ExtraInfo[common.GradleVersionKey]
	}
	common.Log.Infof("[ process SDK]\n")
	if err = android_pure_sdk.SDKProcess(dir); err != nil {
		common.Log.Infof("SDK process fail: %v\n", err)
		return nil, err
	}
	common.Log.Infof("[ process Build Tool]\n")
	if buildToolResult, err = android_build_tool.BuildToolProcess(dir, extraInfo); err != nil {
		common.Log.Infof("Build Tool process fail: %v\n", err)
		return buildToolResult, err
	}
	return &common.ProcessResult{
		Paths:     append(sdkResult.Paths, buildToolResult.Paths...),
		Type:      common.Android,
		Result:    "ok",
		ExtraInfo: buildToolResult.ExtraInfo,
	}, nil
}
