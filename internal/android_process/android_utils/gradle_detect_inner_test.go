package android_utils

import (
	"testing"
)

// TestExtractGradleInfo 测试从gradle-wrapper.properties文件中提取Gradle信息
func TestExtractGradleInfo(t *testing.T) {
	// 测试文件路径
	testFilePath := "test_files/gradle-wrapper.properties"

	// 调用ExtractGradleInfo函数
	info, err := ExtractGradleInfo(testFilePath)
	if err != nil {
		t.Errorf("ExtractGradleInfo failed: %v", err)
		return
	}

	// ValidateDistributionURL
	expectedDistributionURL := `https\://services.gradle.org/distributions/gradle-9.3.0-bin.zip`
	if info.DistributionURL != expectedDistributionURL {
		t.Errorf("Expected DistributionURL %s, got %s", expectedDistributionURL, info.DistributionURL)
	}

	// ValidateDownloadURL
	if info.DownloadURL != expectedDistributionURL {
		t.Errorf("Expected DownloadURL %s, got %s", expectedDistributionURL, info.DownloadURL)
	}

	// ValidateVersion
	expectedVersion := "9.3.0"
	if info.Version != expectedVersion {
		t.Errorf("Expected Version %s, got %s", expectedVersion, info.Version)
	}

	// ValidateFileName
	expectedFileName := "gradle-9.3.0-bin.zip"
	if info.FileName != expectedFileName {
		t.Errorf("Expected FileName %s, got %s", expectedFileName, info.FileName)
	}

	// 打印提取的信息
	t.Logf("ExtractGradleInfo test passed:")
	t.Logf("  DistributionURL: %s", info.DistributionURL)
	t.Logf("  DownloadURL: %s", info.DownloadURL)
	t.Logf("  Version: %s", info.Version)
	t.Logf("  FileName: %s", info.FileName)
}
