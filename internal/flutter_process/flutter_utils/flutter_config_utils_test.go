package flutter_utils

import (
	"os"
	"pi/internal/utils"
	"testing"
)

// TestUpdateVSCodeSettings 测试UpdateVSCodeSettings函数
func TestUpdateVSCodeSettings(t *testing.T) {
	// Create临时目录作为测试根目录
	tempDir, err := os.MkdirTemp("", "test_flutter_config")
	if err != nil {
		t.Fatalf("创建临时目录失败: %v", err)
	}
	defer os.RemoveAll(tempDir)

	// 定义测试用的sdkPath
	testSdkPath := ".fvm/flutter_sdk"

	// 测试场景1: 首次调用，.vscode目录和settings.json文件不存在
	t.Run("首次调用，文件不存在", func(t *testing.T) {
		updated, err := UpdateVSCodeSettings(tempDir, testSdkPath)
		if err != nil {
			t.Errorf("首次调用UpdateVSCodeSettings失败: %v", err)
		}
		if !updated {
			t.Error("首次调用UpdateVSCodeSettings时，应该返回true")
		}

		// Validatesettings.json文件是否创建成功
		settingsFile := utils.GetVSCodeSettingsPath(tempDir)
		if _, err := os.Stat(settingsFile); os.IsNotExist(err) {
			t.Error("settings.json文件未创建成功")
		}
	})

	// 测试场景2: 再次调用，settings.json文件已存在且值相同
	t.Run("再次调用，值相同", func(t *testing.T) {
		updated, err := UpdateVSCodeSettings(tempDir, testSdkPath)
		if err != nil {
			t.Errorf("再次调用UpdateVSCodeSettings失败: %v", err)
		}
		if updated {
			t.Error("再次调用UpdateVSCodeSettings时，值相同应该返回false")
		}
	})

	// 测试场景3: 修改settings.json文件的值后再次调用
	t.Run("修改值后再次调用", func(t *testing.T) {
		// 修改settings.json文件的值
		settingsFile := utils.GetVSCodeSettingsPath(tempDir)
		content := `{
			"flutter.sdk": ".fvm/old_flutter_sdk"
		}`
		err := os.WriteFile(settingsFile, []byte(content), 0644)
		if err != nil {
			t.Fatalf("修改settings.json文件失败: %v", err)
		}

		// 再次调用UpdateVSCodeSettings
		updated, err := UpdateVSCodeSettings(tempDir, testSdkPath)
		if err != nil {
			t.Errorf("修改值后调用UpdateVSCodeSettings失败: %v", err)
		}
		if !updated {
			t.Error("修改值后调用UpdateVSCodeSettings时，应该返回true")
		}
	})
}
