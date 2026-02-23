package utils

import (
	"fmt"
	"io/ioutil"
	"strings"
	"testing"
)

// TestAddUnifiedCompileSdkConfigGroovy 测试AddUnifiedCompileSdkConfigGroovy函数
func TestAddUnifiedCompileSdkConfigGroovy(t *testing.T) {
	// 读取输入文件
	inputPath := "../../test/gradle_mirror_test/build.gradle"
	inputContent, err := ioutil.ReadFile(inputPath)
	if err != nil {
		t.Fatalf("读取输入文件失败: %v", err)
	}

	// 定义预期的compileSdkVersion
	compileSdkVersion := "31"

	// 调用函数处理
	outputContent, hasChanged := AddUnifiedCompileSdkConfigGroovy(string(inputContent), compileSdkVersion)
	if !hasChanged {
		t.Error("未添加compileSdkVersion配置")
	}

	// 输出处理后的内容到文件
	outputPath := "../../test/gradle_mirror_test/build.gradle.output"
	err = ioutil.WriteFile(outputPath, []byte(outputContent), 0644)
	if err != nil {
		t.Fatalf("写入输出文件失败: %v", err)
	}

	fmt.Printf("测试完成！输入文件: %s\n输出文件: %s\n", inputPath, outputPath)

	// Validate结果
	// 1. 检查是否添加了afterEvaluate配置
	if !strings.Contains(outputContent, "afterEvaluate") {
		t.Error("未添加afterEvaluate配置")
	}

	// 2. 检查是否添加了正确的compileSdkVersion
	if !strings.Contains(outputContent, fmt.Sprintf("compileSdkVersion %s", compileSdkVersion)) {
		t.Errorf("未添加正确的compileSdkVersion，预期: %s", compileSdkVersion)
	}

	// 4. 测试二次调用保护
	_, hasChanged = AddUnifiedCompileSdkConfigGroovy(outputContent, compileSdkVersion)
	if hasChanged {
		t.Error("二次调用没有正确保护，重复添加了内容")
	}

	fmt.Println("所有测试通过！")
}
