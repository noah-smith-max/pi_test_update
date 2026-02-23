package flutter_utils

import (
	"os"
	"testing"
)

func TestGetSharedPV(t *testing.T) {
	tests := []struct {
		versionNum   int
		expectedDart string
	}{
		// 2.5.43 -> 3.9
		{20543, "3.9.0"},
		// 2.5.3-2.5.0 -> 3.5
		{20503, "3.5.0"},
		{20500, "3.5.0"},
		// 2.4.0 -> 3.5
		{20400, "3.5.0"},
		// 2.3.5-2.3.4 -> 3.5
		{20305, "3.5.0"},
		{20304, "3.5.0"},
		// 2.3.3-2.3.2 -> 3.4
		{20303, "3.4.0"},
		{20302, "3.4.0"},
		// 2.3.1-2.3.0 -> 3.3
		{20301, "3.3.0"},
		{20300, "3.3.0"},
		// 2.2.3 -> 3.1
		{20203, "3.1.0"},
		// 2.2.2-2.2.1 -> 2.19
		{20202, "2.19.0"},
		{20201, "2.19.0"},
		// 2.2.0-2.1.2 -> 2.18
		{20200, "2.18.0"},
		{20102, "2.18.0"},
		// 2.1.1-2.0.20 -> 2.17
		{20101, "2.17.0"},
		{20020, "2.17.0"},
		// 2.0.18-2.0.7 -> 2.14
		{20018, "2.14.0"},
		{20007, "2.14.0"},
		// 2.0.6-2.0.0 -> 2.12
		{20006, "2.12.0"},
		{20000, "2.12.0"},
		// 0.5.x -> 2.1
		{512, "2.1.0"},
		{500, "2.1.0"},
		// 0.4.x -> 2.0
		{403, "2.0.0"},
		{400, "2.0.0"},
		// 0.3.x -> 1.8
		{303, "1.8.0"},
		{300, "1.8.0"},
		// 0.2.x -> 1.8
		{205, "1.8.0"},
		{200, "1.8.0"},
		// 0.1.x -> 1.8
		{101, "1.8.0"},
	}

	for _, test := range tests {
		result := GetSharedPV(test.versionNum)
		if result != test.expectedDart {
			t.Errorf("versionNum %d: 期望 %s, 实际 %s", test.versionNum, test.expectedDart, result)
		}
	}

	t.Logf("测试通过！GetSharedPV函数正常工作")
}

func TestExtractDartVersionFromPackage(t *testing.T) {
	content := `dependencies:
  shared_preferences: ^2.5.4
  cupertino_icons: ^1.0.8`

	result := extractDartVersionFromPackage(content, "shared_preferences")
	if result == "" {
		t.Errorf("期望提取到shared_preferences的版本，但得到空字符串")
	} else {
		t.Logf("成功提取到shared_preferences的dart版本: %s", result)
	}

	result = extractDartVersionFromPackage(content, "cupertino_icons")
	if result == "" {
		t.Logf("cupertino_icons没有对应的dart版本映射，这是正常的")
	} else {
		t.Logf("cupertino_icons的dart版本: %s", result)
	}
}

func TestExtractDartVersionFromPackageFromFile(t *testing.T) {
	filePath := "test_files/pubspec.yaml.sp"
	content, err := os.ReadFile(filePath)
	if err != nil {
		t.Fatalf("读取文件失败: %v", err)
	}

	result := extractDartVersionFromPackage(string(content), "shared_preferences")
	if result == "" {
		t.Errorf("期望从pubspec.yaml.sp中提取到shared_preferences的版本，但得到空字符串")
	} else {
		t.Logf("成功从pubspec.yaml.sp中提取到shared_preferences的dart版本: %s", result)
	}
}
