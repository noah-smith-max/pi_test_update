package flutter_utils

import (
	"os"
	"testing"
)

func TestCheckFailResult(t *testing.T) {
	// 读取测试文件
	test1Content, err := os.ReadFile("test_files/build_fail/test.xx")
	if err != nil {
		t.Fatalf("无法读取测试文件 test.xx: %v", err)
	}

	test2Content, err := os.ReadFile("test_files/build_fail/test2.xx")
	if err != nil {
		t.Fatalf("无法读取测试文件 test2.xx: %v", err)
	}

	ttContent, err := os.ReadFile("test_files/build_fail/tt.xx")
	if err != nil {
		t.Fatalf("无法读取测试文件 tt.xx: %v", err)
	}

	tests := []struct {
		name      string
		result    string
		wantMatch bool
	}{
		{
			name:      "test.xx - Dart SDK 2.18.0",
			result:    string(test1Content),
			wantMatch: true,
		},
		{
			name:      "test2.xx - Dart SDK 2.17.6",
			result:    string(test2Content),
			wantMatch: true,
		},
		{
			name:      "tt.xx - 依赖冲突",
			result:    string(ttContent),
			wantMatch: true,
		},
		{
			name:      "无 SDK version 内容",
			result:    "some random error message without sdk version",
			wantMatch: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			gotMatch := checkFailResult(tt.result)
			if gotMatch != tt.wantMatch {
				t.Errorf("checkFailResult() = %v, want %v", gotMatch, tt.wantMatch)
			}
		})
	}
}

func TestExtractDependencyConflicts(t *testing.T) {
	// 读取测试文件
	ttContent, err := os.ReadFile("test_files/build_fail/tt.xx")
	if err != nil {
		t.Fatalf("无法读取测试文件 tt.xx: %v", err)
	}

	pkgName, pkgVersion := extractDependencyConflicts(string(ttContent))

	// Validate提取到冲突信息
	if pkgName == "" || pkgVersion == "" {
		t.Error("期望提取到依赖冲突，但没有找到")
	}

	// Validate提取的是 and 后面的 depends on 的 dependency 和 version（去掉^符号）
	if pkgName != "meta" {
		t.Errorf("期望 dependency name 为 meta，但得到 %s", pkgName)
	}
	if pkgVersion != "1.16.0" {
		t.Errorf("期望 dependency version 为 1.16.0，但得到 %s", pkgVersion)
	}

	t.Logf("成功提取: dependency=%s, version=%s", pkgName, pkgVersion)
}
