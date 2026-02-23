package android_utils

import (
	"testing"
)

// TestParseGradleVersions 测试parseGradleVersions函数
func TestParseGradleVersions(t *testing.T) {
	tests := []struct {
		name     string
		filePath string
		expected map[string]string
	}{
		{
			name:     "build.gradle.kts.main2文件",
			filePath: "/Users/kakusei/Documents/GitHub/panda_all/src/android_process/utils/test_files/build.gradle.kts.main2",
			expected: map[string]string{
				"objectboxVersion":   "5.1.0",
				"_compileSdkVersion": "35",
				"_targetSdkVersion":  "33",
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Create版本映射
			versions := make(map[string]string)
			
			// 调用parseGradleVersions函数
			parseGradleVersions(tt.filePath, versions)
			
			// Validate结果
			for key, expectedValue := range tt.expected {
				if actualValue, ok := versions[key]; !ok {
					t.Errorf("未提取到键 '%s'", key)
				} else if actualValue != expectedValue {
					t.Errorf("键 '%s' 的值不匹配: 期望 '%s', 实际 '%s'", key, expectedValue, actualValue)
				} else {
					t.Logf("✓ 成功提取: %s = %s", key, actualValue)
				}
			}
			
			// Validate是否提取了所有期望的键
			if len(versions) < len(tt.expected) {
				t.Errorf("提取的键数量不足: 期望 %d, 实际 %d", len(tt.expected), len(versions))
			}
		})
	}
}
