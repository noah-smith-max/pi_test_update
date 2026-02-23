package android_main

import (
	"pi/internal/android_process/android_build_tool"
	"pi/internal/android_process/android_gradle"
	"pi/internal/android_process/android_utils"
	"pi/internal/common"
	"pi/internal/utils"
)

func AndroidDetect(dir string, extraInfo map[string]string) (*common.ProcessResult, error) {
	result := &common.ProcessResult{}
	var err error
	requirementsList := []*common.BuildToolRequirement{}

	utils.PrintSubStepInfo("Android")
	if err = android_gradle.DetectGradle(dir); err != nil {
		return result, err
	}
	utils.PrintInfo("Gradle", common.OutputProject.Android.GradleInfo.Version)
	utils.PrintInfo("Android Tools", "latest")

	if requirementsList, err = android_build_tool.DetectProjectRequirements(dir, extraInfo); err != nil {
		common.Log.Errorf("Detect project requirements fail: %v\n", err)
		return result, err
	}
	android_utils.AddAndroidRequirementsToOutput(requirementsList)
	utils.PrintRequirements(common.OutputProject.Android.AndroidItem)
	return result, nil
}
