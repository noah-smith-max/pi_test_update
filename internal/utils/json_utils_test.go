package utils

import (
	"os"
	"path/filepath"
	"testing"
)

// TestEnsureJSONKeyExists 测试EnsureJSONKeyExists函数
func TestEnsureJSONKeyExists(t *testing.T) {
	// Create临时目录作为测试根目录
	tempDir, err := os.MkdirTemp("", "test_json_utils")
	if err != nil {
		t.Fatalf("创建临时目录失败: %v", err)
	}
	defer os.RemoveAll(tempDir)

	// 定义测试用的文件路径
	testFile := filepath.Join(tempDir, "test_settings.json")

	// 测试场景1: 文件不存在，添加新key-value
	t.Run("文件不存在，添加新key-value", func(t *testing.T) {
		updated, err := EnsureJSONKeyExists(testFile, "test.key", "test.value")
		if err != nil {
			t.Errorf("添加新key-value失败: %v", err)
		}
		if !updated {
			t.Error("添加新key-value时，应该返回true")
		}

		// Validate文件是否创建成功
		if _, err := os.Stat(testFile); os.IsNotExist(err) {
			t.Error("测试文件未创建成功")
		}
	})

	// 测试场景2: 文件存在，key存在且值相同
	t.Run("文件存在，key存在且值相同", func(t *testing.T) {
		updated, err := EnsureJSONKeyExists(testFile, "test.key", "test.value")
		if err != nil {
			t.Errorf("检查key-value失败: %v", err)
		}
		if updated {
			t.Error("key存在且值相同时，应该返回false")
		}
	})

	// 测试场景3: 文件存在，key存在但值不同
	t.Run("文件存在，key存在但值不同", func(t *testing.T) {
		updated, err := EnsureJSONKeyExists(testFile, "test.key", "new.value")
		if err != nil {
			t.Errorf("修改key-value失败: %v", err)
		}
		if !updated {
			t.Error("key存在但值不同时，应该返回true")
		}
	})

	// 测试场景4: 文件存在，添加新key-value
	t.Run("文件存在，添加新key-value", func(t *testing.T) {
		updated, err := EnsureJSONKeyExists(testFile, "new.key", "new.value")
		if err != nil {
			t.Errorf("添加新key-value失败: %v", err)
		}
		if !updated {
			t.Error("添加新key-value时，应该返回true")
		}
	})

	// 测试场景5: 目录不存在，创建目录并添加key-value
	t.Run("目录不存在，创建目录并添加key-value", func(t *testing.T) {
		subDirFile := filepath.Join(tempDir, "subdir", "test_settings.json")
		updated, err := EnsureJSONKeyExists(subDirFile, "test.key", "test.value")
		if err != nil {
			t.Errorf("创建目录并添加key-value失败: %v", err)
		}
		if !updated {
			t.Error("创建目录并添加key-value时，应该返回true")
		}

		// Validate文件是否创建成功
		if _, err := os.Stat(subDirFile); os.IsNotExist(err) {
			t.Error("测试文件未创建成功")
		}
	})
}

// TestEnsureJSONKeysExists 测试EnsureJSONKeysExists函数
func TestEnsureJSONKeysExists(t *testing.T) {
	// Create临时目录作为测试根目录
	tempDir, err := os.MkdirTemp("", "test_json_utils")
	if err != nil {
		t.Fatalf("创建临时目录失败: %v", err)
	}
	defer os.RemoveAll(tempDir)

	// 定义测试用的文件路径
	testFile := filepath.Join(tempDir, "test_settings.json")

	// 测试场景1: 文件不存在，添加多个key-value
	t.Run("文件不存在，添加多个key-value", func(t *testing.T) {
		keys := map[string]interface{}{
			"test.key1": "test.value1",
			"test.key2": "test.value2",
		}
		updated, err := EnsureJSONKeysExists(testFile, keys)
		if err != nil {
			t.Errorf("添加多个key-value失败: %v", err)
		}
		if !updated {
			t.Error("添加多个key-value时，应该返回true")
		}

		// Validate文件是否创建成功
		if _, err := os.Stat(testFile); os.IsNotExist(err) {
			t.Error("测试文件未创建成功")
		}
	})

	// 测试场景2: 文件存在，所有key存在且值相同
	t.Run("文件存在，所有key存在且值相同", func(t *testing.T) {
		keys := map[string]interface{}{
			"test.key1": "test.value1",
			"test.key2": "test.value2",
		}
		updated, err := EnsureJSONKeysExists(testFile, keys)
		if err != nil {
			t.Errorf("检查多个key-value失败: %v", err)
		}
		if updated {
			t.Error("所有key存在且值相同时，应该返回false")
		}
	})

	// 测试场景3: 文件存在，部分key存在但值不同
	t.Run("文件存在，部分key存在但值不同", func(t *testing.T) {
		keys := map[string]interface{}{
			"test.key1": "new.value1",
			"test.key3": "test.value3",
		}
		updated, err := EnsureJSONKeysExists(testFile, keys)
		if err != nil {
			t.Errorf("修改部分key-value失败: %v", err)
		}
		if !updated {
			t.Error("部分key存在但值不同时，应该返回true")
		}
	})
}
