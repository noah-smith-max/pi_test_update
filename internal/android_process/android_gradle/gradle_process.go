package android_gradle

import (
	"pi/internal/android_process/android_utils"
	"pi/internal/common"
	"pi/internal/utils"
)

func GradleProcess(rootDir string) (*common.ProcessResult, error) {
	gradleInfo := common.OutputProject.Android.GradleInfo
	if gradleInfo.Version == "" {
		common.Log.Errorf("unknown gradle version")
		return nil, nil
	}
	result := &common.ProcessResult{
		Result: "ok",
		ExtraInfo: map[string]string{
			"gradleVersion": gradleInfo.Version,
		},
	}
	common.Log.Infof("[check Gradle download status]\n")
	common.Log.Infof("check gradle %s install...\n", gradleInfo.Version)

	statusResult, err := android_utils.CheckGradleInstallation(gradleInfo.Version, gradleInfo.DistributionURL)
	if err != nil {
		common.Log.Errorf("check gradle %s install fail: %v\n", gradleInfo.Version, err)
	}

	common.Log.Debugf("[Gradle info] version: %s, distributionURL: %s, downloadURL: %s\n",
		gradleInfo.Version, gradleInfo.DistributionURL, gradleInfo.DownloadURL)
	if statusResult == nil {
		statusResult = &common.GradleInstallationStatus{}
	}
	fileCheckResult := &common.GradleInstallationStatus{
		DistributionURL:  gradleInfo.DistributionURL, // "https\\://services.gradle.org/distributions/gradle-7.5-all.zip"
		Version:          gradleInfo.Version,         // "7.5"
		FileName:         gradleInfo.FileName,        // "gradle-7.5-all.zip"
		DownloadURL:      gradleInfo.DownloadURL,     // "https\\://services.gradle.org/distributions/gradle-7.5-all.zip"
		IsInstalled:      statusResult.IsInstalled,
		InstallationPath: statusResult.InstallationPath, //"C:\\Users\\admin\\.gradle\\wrapper\\dists\\gradle-7.5-all\\6qsw290k5lz422uaf8jf6m7co"
		DownloadPath:     statusResult.DownloadPath,     // "C:\\Users\\admin\\.gradle\\wrapper\\dists"
	}
	common.Log.Debugf("[Gradle install status] check done - isInstalled: %v, installPath: %s\n",
		fileCheckResult.IsInstalled, fileCheckResult.InstallationPath)
	if !fileCheckResult.IsInstalled {
		common.Log.Infof("[exec download]\n")
		common.Log.Infof("Gradle version %s not installed, start prepare download...\n", fileCheckResult.Version)
		installed := utils.CheckAndInstallGradlePath(fileCheckResult.InstallationPath)
		if installed {
			fileCheckResult.IsInstalled = true
			utils.PrintInstall("Gradle", gradleInfo.Version)
		} else {
			mirrorConfig := common.GetDefaultMirrorConfig()
			gradleMirrorURLs := mirrorConfig.GetMirrorURLs("gradle")
			var downloadUrls []string
			for _, mirrorURL := range gradleMirrorURLs {
				fullURL := common.GetFullDownloadURL(mirrorURL, fileCheckResult.FileName)
				downloadUrls = append(downloadUrls, fullURL)
			}
			if fileCheckResult.DownloadURL != "" {
				downloadUrls = append(downloadUrls, fileCheckResult.DownloadURL)
			}
			downloadTask := &common.DownloadTask{
				FileName:      fileCheckResult.FileName,
				DownloadPath:  fileCheckResult.DownloadPath,
				DownloadUrls:  downloadUrls,
				ComponentName: "Gradle",
				Version:       fileCheckResult.Version,
			}
			// 执行下载
			err := utils.StartDownload(downloadTask)
			if err != nil {
				common.Log.Errorf("download gradle failed: %v\n", err)
				return nil, err
			} else {
				// 下载成功后处理文件
				processLog, err := android_utils.ProcessWithDistributionURL(
					fileCheckResult.DownloadPath, fileCheckResult.FileName,
					fileCheckResult.DistributionURL)
				if err != nil {
					common.Log.Errorf("deal download file failed: %v\n", err)
				} else {
					common.Log.Infof("deal download file success: %+v\n", processLog)
				}
				utils.PrintInstall("Gradle", gradleInfo.Version)
			}
		}
	} else {
		utils.PrintInstall("Gradle", gradleInfo.Version)
	}
	// 返回处理结果
	return result, nil
}
