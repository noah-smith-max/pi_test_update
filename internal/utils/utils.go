package utils

import (
	"bufio"
	"crypto/md5"
	"encoding/json"
	"fmt"
	"io"
	"math/big"
	"os"
	"os/exec"
	"path/filepath"
	"pi/internal/common"
	"regexp"
	"runtime"
	"strconv"
	"strings"
	"sync"
	"time"
)

// Precompile regular expressions for better performance
var (
	// Match all non-printable characters (ASCII range)
	nonPrintableCharsRegex = regexp.MustCompile(`[^\x20-\x7E]+`)
	// Maximum output line length, can be dynamically modified
	MaxLineLength = 80 // Default set to 50 characters
)

// GetTerminalWidth gets the width of the current terminal window
func GetTerminalWidth() int {
	if runtime.GOOS != "windows" {
		// Not supported on non-Windows systems, return default value
		return MaxLineLength
	}

	// On Windows, we can use the mode command to get console information
	cmd := exec.Command("mode")
	output, err := cmd.Output()
	if err != nil {
		// Command execution failed, return default value
		return MaxLineLength
	}

	// Parse command output to find width information
	outputStr := string(output)
	lines := strings.Split(outputStr, "\n")
	for _, line := range lines {
		// Find line containing "Columns"
		if strings.Contains(line, "Columns") {
			// Extract number part
			parts := strings.Fields(line)
			if len(parts) >= 2 {
				if width, err := strconv.Atoi(parts[len(parts)-1]); err == nil {
					return width
				}
			}
		}
	}

	// No width information found, return default value
	return MaxLineLength
}

// LogType log type enumeration (with string values)
type LogType string

// Log type constant definitions
const (
	// LogTypeGradleDownloadCheck Gradle download check log
	LogTypeGradleDownloadCheck LogType = "gradle_download_check"
	// LogTypeGradleAnalysis Gradle version analysis log
	LogTypeGradleAnalysis LogType = "gradle_analysis"
	// LogTypeGradleProcess Gradle process log
	LogTypeGradleProcess LogType = "gradle_process"
	// LogTypeProjectPattern Project pattern analysis log
	LogTypeProjectPattern LogType = "project_pattern"
	// LogTypeProjectPatternInfo Project pattern info log
	LogTypeProjectPatternInfo LogType = "project_pattern_info"
	// LogTypeDownloadPrepare Download prepare log
	LogTypeDownloadPrepare LogType = "download_prepare"
	// LogTypeDownloadResult Download result log
	LogTypeDownloadResult LogType = "download_result"
	// LogTypeDownloadRequirements Download requirements check log
	LogTypeDownloadRequirements LogType = "download_requirements"
	// LogTypeJavaAnalysis Java analysis log
	LogTypeJavaAnalysis LogType = "java_analysis"
	// LogTypeJavaConfigCheck Java configuration check log
	LogTypeJavaConfigCheck LogType = "java_config_check"
	// LogTypeJavaProcess Java process log
	LogTypeJavaProcess LogType = "java_process"
	// LogTypePureSDKAnalysis Pure SDK analysis log
	LogTypePureSDKAnalysis LogType = "pure_sdk_analysis"
	// LogTypeFlutterAnalysis Flutter analysis log
	LogTypeFlutterAnalysis LogType = "flutter_analysis"
	// LogTypeFlutterProcess Flutter process log
	LogTypeFlutterProcess LogType = "flutter_process"
	// LogTypeFlutterInstallCheck Flutter installation check log
	LogTypeFlutterInstallCheck LogType = "flutter_install_check"
)

// Log switch array - used to control which types of logs need to be output
var EnabledLogTypes = []LogType{
	// LogTypeGradleDownloadCheck,
	// LogTypeGradleAnalysis,
	// LogTypeGradleProcess,
	// LogTypeProjectPattern,
	// LogTypeProjectPatternInfo,
	LogTypeDownloadPrepare,
	LogTypeDownloadResult,
	LogTypeDownloadRequirements,
	LogTypeJavaAnalysis,
	LogTypeJavaConfigCheck,
	LogTypeJavaProcess,
	LogTypePureSDKAnalysis,
	LogTypeFlutterAnalysis,
	LogTypeFlutterInstallCheck,
} // Enable all log types by default

// System type constant definitions
const (
	Windows = "windows"
	Linux   = "linux"
	Darwin  = "darwin" // macOS
)

// GetSystemType gets the current operating system type
func GetSystemType() string {
	// runtime.GOOS returns the current running operating system type
	// Possible values: windows, linux, darwin (macOS)
	return runtime.GOOS
}

// GetLogDirectory gets the absolute path of the log directory (static method)
func GetLogDirectory() (string, error) {
	// Get executable file path
	exePath, err := os.Executable()
	if err != nil {
		// If failed to get executable path, use current working directory as alternative
		currentDir, wdErr := os.Getwd()
		if wdErr != nil {
			return "", fmt.Errorf("failed to get executable path and current directory: %v, %v", err, wdErr)
		}
		logDir := filepath.Join(currentDir, "log")
		// Ensure directory exists
		if _, err := os.Stat(logDir); os.IsNotExist(err) {
			err = os.MkdirAll(logDir, 0755)
			if err != nil {
				return "", fmt.Errorf("failed to create directory: %v", err)
			}
		}
		return filepath.Abs(logDir)
	}

	// Get executable file directory
	exeDir := filepath.Dir(exePath)

	// Get parent directory of executable file directory (i.e., parent directory of pi.exe)
	parentDir := filepath.Dir(exeDir)

	// Create log folder in parent directory
	logDir := filepath.Join(parentDir, "log")

	// Ensure log directory exists
	if _, err := os.Stat(logDir); os.IsNotExist(err) {
		err = os.MkdirAll(logDir, 0755)
		if err != nil {
			return "", fmt.Errorf("failed to create directory: %v", err)
		}
	}

	// Return absolute path
	absPath, err := filepath.Abs(logDir)
	if err != nil {
		return logDir, nil // Return relative path as alternative
	}
	return absPath, nil
}

// SaveToJSONFile saves data to JSON file
// Accepts LogType parameter, gets baseName directly from enumeration
func SaveToJSONFile(data interface{}, logType LogType) (string, error) {
	if !common.Log.Verbose {
		return "", nil
	}
	// Check if enabled
	if !isLogTypeEnabled(logType) {
		// common.Log.Debugf("Debug: Log type %v is disabled, skipping save\n", logType)
		return "", nil
	}
	// Get baseName from logType
	baseName := string(logType)

	// Get log directory, do not save if failed
	logDir, err := GetLogDirectory()
	if err != nil {
		return "", err
	}

	timestamp := time.Now().Format("1504") // 时分格式
	fileName := fmt.Sprintf("%s_%s.json", baseName, timestamp)
	filePath := filepath.Join(logDir, fileName)

	// 转换为绝对路径以确保一致性
	absPath, err := filepath.Abs(filePath)
	if err != nil {
		common.Log.Debugf("调试: 转换为绝对路径失败: %v，使用相对路径: %s\n", err, filePath)
		absPath = filePath
	}
	// common.Log.Debugf("调试: 尝试创建文件: %s\n", absPath)

	file, err := os.Create(absPath)
	if err != nil {
		return "", err
	}
	defer file.Close()

	encoder := json.NewEncoder(file)
	encoder.SetIndent("", "  ")
	if err := encoder.Encode(data); err != nil {
		return "", err
	}

	// common.Log.Debugf("调试: 文件保存成功: %s\n", absPath)
	return absPath, nil
}

func SaveProjectResult(dir string) (string, error) {
	// 获取当前运行文件的路径
	exePath, err := os.Executable()
	if err != nil {
		return "", fmt.Errorf("获取可执行文件路径失败: %v", err)
	}

	// 获取可执行文件所在目录
	exeDir := filepath.Dir(exePath)

	// 在同级目录下创建result文件夹
	resultDir := filepath.Join(exeDir, "result")

	// 确保result目录存在
	if _, err := os.Stat(resultDir); os.IsNotExist(err) {
		err = os.MkdirAll(resultDir, 0755)
		if err != nil {
			return "", fmt.Errorf("创建result目录失败: %v", err)
		}
	}

	// 生成文件名：Project_文件夹名_年月日时分.json
	timestamp := time.Now().Format("200601021504") // 年月日时分格式
	fileName := fmt.Sprintf("Project_%s_%s.json", dir, timestamp)
	filePath := filepath.Join(resultDir, fileName)

	// 转换为绝对路径以确保一致性
	absPath, err := filepath.Abs(filePath)
	if err != nil {
		common.Log.Debugf("调试: 转换为绝对路径失败: %v，使用相对路径: %s\n", err, filePath)
		absPath = filePath
	}

	// common.Log.Debugf("调试: 尝试创建项目结果文件: %s\n", absPath)

	// Create文件并保存数据
	file, err := os.Create(absPath)
	if err != nil {
		return "", fmt.Errorf("创建文件失败: %v", err)
	}
	defer file.Close()

	encoder := json.NewEncoder(file)
	encoder.SetIndent("", "  ")
	if err := encoder.Encode(common.OutputProject); err != nil {
		return "", fmt.Errorf("编码JSON数据失败: %v", err)
	}

	// common.Log.Debugf("调试: 项目结果文件保存成功: %s\n", absPath)
	return absPath, nil
}

// isLogTypeEnabled 检查指定类型的日志是否启用
func isLogTypeEnabled(logType LogType) bool {
	for _, enabledType := range EnabledLogTypes {
		if enabledType == logType {
			return true
		}
	}
	return false
}

func GetDownloadDirectory(subDir string) string {
	if GetConfig().TestMode {
		downloadDir := filepath.Join("d:\\pi_test", "download", subDir)
		return downloadDir
	}
	if runtime.GOOS == "windows" {
		// CheckD盘是否存在
		if _, err := os.Stat("d:\\"); os.IsNotExist(err) {
			// D盘不存在，使用C盘作为替代
			common.Log.Warningf("D not exist \n")
			return filepath.Join("c:\\piData", subDir)
		} else {
			return filepath.Join("d:\\piData", subDir)
		}
	}
	execPath, err := os.Executable()
	if err == nil {
		execDir := filepath.Dir(execPath)
		downloadDir := filepath.Join(execDir, "download", subDir)
		return downloadDir
	}
	return ""
}
func GetPiPath() string {
	return GetDownloadDirectory("PiPath")
}

// Contains 检查字符串数组是否包含指定字符串
func Contains(slice []string, item string) bool {
	for _, s := range slice {
		if s == item {
			return true
		}
	}
	return false
}

// CalculateSHA1 计算字符串的SHA-1哈希值
// 返回小写的十六进制字符串表示
func CalculateSHA1(input string) string {
	// 注意：此函数不再用于Gradle哈希计算，但保留以兼容现有代码
	// 实际的Gradle哈希计算已迁移到CalculateGradleHash函数
	hash := md5.New()
	hash.Write([]byte(input))
	return fmt.Sprintf("%x", hash.Sum(nil))
}

// CalculateGradleHash 专门用于计算Gradle distributionUrl的哈希值
// 完全按照Gradle官方PathAssembler类的实现逻辑：使用MD5算法并转换为36进制字符串
func CalculateGradleHash(distributionUrl string) string {
	// Java的String.getBytes()使用平台默认编码，在大多数平台上是UTF-8或ASCII
	// 但为了确保一致性，我们直接使用字节数组
	normalizedURL := strings.ReplaceAll(distributionUrl, "\\", "")
	hashBytes := md5.Sum([]byte(normalizedURL))

	// 将哈希字节转换为大整数，然后转换为36进制字符串
	// 这与Java中的 new BigInteger(1, messageDigest.digest()).toString(36) 对应
	num := new(big.Int)
	// 注意：我们需要确保使用的是无符号表示，就像Java中的BigInteger(1, bytes)
	num.SetBytes(hashBytes[:])

	// 转换为36进制字符串
	return num.Text(36)
}

func ConvertToUTF8(data []byte) (string, error) {
	return string(data), nil
}

// ConvertAGPVersionToInt 将AGP版本字符串转换为整数表示
// 例如: "4.1.0" -> 40100, "3.2" -> 30200, "3.1.1" -> 30101
func ConvertAGPVersionToInt(version string) (int, error) {
	parts := strings.Split(version, ".")
	var major, minor, patch int = 0, 0, 0
	var err error

	// Parse主版本号
	if len(parts) > 0 && parts[0] != "" {
		major, err = strconv.Atoi(parts[0])
		if err != nil {
			return 0, fmt.Errorf("无效的AGP版本格式: %s", version)
		}
	}

	// Parse次版本号
	if len(parts) > 1 && parts[1] != "" {
		minor, err = strconv.Atoi(parts[1])
		if err != nil {
			return 0, fmt.Errorf("无效的AGP版本格式: %s", version)
		}
	}
	if len(parts) > 2 && parts[2] != "" {
		patch, _ = strconv.Atoi(parts[2])
	}

	// 转换为整数表示: major * 10000 + minor * 100
	return major*10000 + minor*100 + patch, nil
}

// 定义互斥锁确保输出的原子性
var outputMutex sync.Mutex

// 初始化函数，程序启动时自动获取终端宽度
func init() {
	// 程序启动时获取终端宽度并设置为默认值
	MaxLineLength = GetTerminalWidth() - 5 // 预留5个字符的安全空间
}

// 统一处理输出流的函数
func handleOutputStream(outputStream io.Reader, allOutput *strings.Builder, isVerbose bool) {
	reader := bufio.NewReader(outputStream)
	buffer := make([]byte, 1024)

	for {
		n, err := reader.Read(buffer)
		if err != nil {
			if err != io.EOF {
				common.Log.Infof("读取输出失败: %v\n", err)
			}
			break
		}

		// 转换为字符串并过滤非可打印字符
		outputStr := string(buffer[:n])
		// 移除非可打印字符
		outputStr = nonPrintableCharsRegex.ReplaceAllString(outputStr, "")

		// 限制输出长度，超过30个字符将换行显示
		if !common.Log.Verbose {
			if len(outputStr) > MaxLineLength {
				outputStr = outputStr[:MaxLineLength]
			}
		}

		// 如果处理后有内容，显示在同一行
		if outputStr != "" {
			// 使用互斥锁确保输出的原子性
			outputMutex.Lock()
			// 清空当前行并显示
			if common.IsMain {
				if !common.Log.Verbose {
					fmt.Print("\r\x1B[K")
				}
				fmt.Print(outputStr)
			} else {
				if isVerbose {
					fmt.Println(outputStr)
				} else {
					PrintSpecialInfoN(outputStr)
				}
				// fmt.Println(outputStr)
			}
			outputMutex.Unlock()
		}

		// 将原始内容添加到总输出
		allOutput.Write(buffer[:n])
	}
}

// ExecuteCommandWithInput 执行命令并将指定的输入通过标准输入传递给命令，同时实时输出结果
// cmdPath: 命令路径
// args: 命令参数
// input: 要传递给命令的标准输入内容
// workingDir: 工作目录（可选，空字符串表示当前目录）
// 返回: 所有输出的字符串和可能的错误
func ExecuteCommandWithInput(cmdPath string, args []string, input string, workingDir string) (string, error) {
	// 将参数数组格式化为空格分隔的字符串
	argsString := strings.Join(args, " ")
	common.Log.Infof("正在执行命令: %s %s\n", cmdPath, argsString)
	// Create命令
	cmd := exec.Command(cmdPath, args...)

	// 设置工作目录（如果提供）
	if workingDir != "" {
		cmd.Dir = workingDir
	}

	// 获取标准输入管道
	stdin, err := cmd.StdinPipe()
	if err != nil {
		return "", fmt.Errorf("获取标准输入管道失败: %v", err)
	}

	// 获取标准输出管道
	stdout, err := cmd.StdoutPipe()
	if err != nil {
		return "", fmt.Errorf("获取标准输出管道失败: %v", err)
	}

	// 不处理标准错误输出，将其重定向到输出收集器
	var allOutput strings.Builder
	cmd.Stderr = &allOutput

	// 开始执行命令
	if err := cmd.Start(); err != nil {
		return "", fmt.Errorf("启动命令失败: %v", err)
	}

	// 写入标准输入
	SafeGo(func() {
		defer stdin.Close()
		io.WriteString(stdin, input)
	})

	// 只处理标准输出
	SafeGo(func() {
		handleOutputStream(stdout, &allOutput, false)
	})

	// 等待命令执行完成
	err = cmd.Wait()

	// 获取所有输出的结果
	result := allOutput.String()

	return result, err
}

func HandleUnsupportedMirrorComponent(componentType common.ComponentType, version string) bool {
	// 提示用户不支持的国内镜像下载组件
	fmt.Printf("警告: 不支持的国内镜像下载组件 %s: %s\n", componentType, version)
	fmt.Print("是否修改项目配置降低版本号以继续操作？(yes/no): ")
	// 读取用户输入
	reader := bufio.NewReader(os.Stdin)
	input, err := reader.ReadString('\n')
	if err != nil {
		common.Log.Infof("读取用户输入失败: %v\n", err)
		return false
	}

	// 去除输入字符串的前后空白字符并转换为小写
	input = strings.TrimSpace(strings.ToLower(input))

	// 如果用户输入y，则返回true表示需要修改项目配置
	if input == "yes" {
		common.UnsupportCT = componentType
		panic("触发panic，直接返回顶层")
	}
	os.Exit(1)
	// 其他情况（包括输入n或其他任何输入）都返回false表示退出
	return false
}

// ExecuteCommandQuietly 执行命令但不实时打印输出，只返回结果
// cmdPath: 命令路径
// args: 命令参数
// workingDir: 工作目录（可选，空字符串表示当前目录）
// 返回: 所有输出的字符串和可能的错误
func ExecuteCommandQuietly(cmdName string, args []string, workingDir string) (string, error) {
	// Create命令
	cmd := exec.Command(cmdName, args...)

	// 设置工作目录（如果提供）
	if workingDir != "" {
		cmd.Dir = workingDir
	}

	// 执行命令并获取所有输出
	output, err := cmd.CombinedOutput()
	if err != nil {
		return string(output), fmt.Errorf("执行命令失败: %v，输出: %s", err, string(output))
	}

	// 返回输出结果
	return string(output), nil
}

// AddToPathEnvVariable 添加路径到PATH环境变量
// pathToAdd: 要添加的路径
func AddToPathEnvVariable(pathToAdd string) error {
	if pathToAdd == "" {
		return fmt.Errorf("路径不能为空")
	}

	currentPath := os.Getenv("PATH")
	var newPath string

	// Check操作系统类型
	if runtime.GOOS == "windows" {
		// Windows系统：使用分号分隔
		newPath = pathToAdd + ";" + currentPath
		os.Setenv("PATH", newPath)
	} else {
		// Linux/Mac系统：使用冒号分隔
		newPath = pathToAdd + ":" + currentPath
		os.Setenv("PATH", newPath)
	}

	return nil
}

// ExecuteCommandWithRealtimeOutput 执行命令并实时输出结果
// cmdPath: 命令路径
// args: 命令参数
// workingDir: 工作目录（可选，空字符串表示当前目录）
// 返回: 所有输出的字符串和可能的错误
func ExecuteCommandWithRealtimeOutput(cmdName string, args []string, workingDir string) (string, error) {
	return executeCommandWithRealtimeOutputInner(cmdName, args, workingDir, false)
}

func ExecuteCommandWithRealtimeOutputVerbose(cmdName string, args []string, workingDir string) (string, error) {
	return executeCommandWithRealtimeOutputInner(cmdName, args, workingDir, true)
}

// ExecuteCommandWithRealtimeOutputWithEnv 执行命令并实时输出结果，支持环境变量
// cmdPath: 命令路径
// args: 命令参数
// workingDir: 工作目录（可选，空字符串表示当前目录）
// env: 环境变量map
// 返回: 所有输出的字符串和可能的错误
func ExecuteCommandWithRealtimeOutputWithEnv(cmdName string, args []string, workingDir string, env map[string]string) (string, error) {
	return executeCommandWithRealtimeOutputInnerWithEnv(cmdName, args, workingDir, false, env)
}

// ExecuteCommandWithRealtimeOutput 执行命令并实时输出结果
// cmdPath: 命令路径
// args: 命令参数
// workingDir: 工作目录（可选，空字符串表示当前目录）
// 返回: 所有输出的字符串和可能的错误
func executeCommandWithRealtimeOutputInner(cmdName string, args []string, workingDir string, isVerbose bool) (string, error) {
	// 将参数数组格式化为空格分隔的字符串
	argsString := strings.Join(args, " ")
	common.Log.Infof("正在执行命令: %s %s\n", cmdName, argsString)
	// Create命令
	cmd := exec.Command(cmdName, args...)
	startStr := cmdName + " " + strings.Join(args, " ")
	if common.IsMain {
		if !common.Log.Verbose {
			fmt.Print("\r\x1B[K")
		}
		fmt.Print(startStr)
	} else {
		if isVerbose {
			fmt.Println(startStr)
		} else {
			PrintSpecialInfoN(startStr)
		}
	}
	// 设置工作目录（如果提供）
	if workingDir != "" {
		cmd.Dir = workingDir
	}

	// 获取标准输出管道
	stdout, err := cmd.StdoutPipe()
	if err != nil {
		return "", fmt.Errorf("获取标准输出管道失败: %v", err)
	}

	// 获取标准错误管道
	stderr, err := cmd.StderrPipe()
	if err != nil {
		return "", fmt.Errorf("获取标准错误管道失败: %v", err)
	}

	// Create一个变量来收集所有输出
	var allOutput strings.Builder

	// 开始执行命令
	if err := cmd.Start(); err != nil {
		return "", fmt.Errorf("启动命令失败: %v", err)
	}

	// Handle标准输出
	SafeGo(func() {
		handleOutputStream(stdout, &allOutput, isVerbose)
	})

	// Handle标准错误输出
	SafeGo(func() {
		handleOutputStream(stderr, &allOutput, isVerbose)
	})

	// 等待命令执行完成
	err = cmd.Wait()

	// 获取所有输出的结果
	result := allOutput.String()

	return result, err
}

// executeCommandWithRealtimeOutputInnerWithEnv 执行命令并实时输出结果，支持环境变量
func executeCommandWithRealtimeOutputInnerWithEnv(cmdName string, args []string, workingDir string, isVerbose bool, env map[string]string) (string, error) {
	// 将参数数组格式化为空格分隔的字符串
	argsString := strings.Join(args, " ")
	common.Log.Infof("正在执行命令: %s %s\n", cmdName, argsString)
	// Create命令
	cmd := exec.Command(cmdName, args...)
	startStr := cmdName + " " + strings.Join(args, " ")
	if common.IsMain {
		if !common.Log.Verbose {
			fmt.Print("\r\x1B[K")
		}
		fmt.Print(startStr)
	} else {
		if isVerbose {
			fmt.Println(startStr)
		} else {
			PrintSpecialInfoN(startStr)
		}
	}
	// 设置工作目录（如果提供）
	if workingDir != "" {
		cmd.Dir = workingDir
	}

	// 设置环境变量（先继承当前进程的环境变量，再追加自定义环境变量）
	if len(env) > 0 {
		// 获取当前进程的环境变量
		currentEnv := os.Environ()
		cmd.Env = append(cmd.Env, currentEnv...)
		// 追加自定义环境变量
		for key, value := range env {
			if value != "" {
				cmd.Env = append(cmd.Env, fmt.Sprintf("%s=%s", key, value))
			}
		}
	}

	// 获取标准输出管道
	stdout, err := cmd.StdoutPipe()
	if err != nil {
		return "", fmt.Errorf("获取标准输出管道失败: %v", err)
	}

	// 获取标准错误管道
	stderr, err := cmd.StderrPipe()
	if err != nil {
		return "", fmt.Errorf("获取标准错误管道失败: %v", err)
	}

	// Create一个变量来收集所有输出
	var allOutput strings.Builder

	// 开始执行命令
	if err := cmd.Start(); err != nil {
		return "", fmt.Errorf("启动命令失败: %v", err)
	}

	// Handle标准输出
	SafeGo(func() {
		handleOutputStream(stdout, &allOutput, isVerbose)
	})

	// Handle标准错误输出
	SafeGo(func() {
		handleOutputStream(stderr, &allOutput, isVerbose)
	})

	// 等待命令执行完成
	err = cmd.Wait()

	// 获取所有输出的结果
	result := allOutput.String()

	return result, err
}

// ExecuteCommandWithHint 执行命令并在执行过程中定期显示提示信息
// cmdName: 命令名称
// args: 命令参数
// workingDir: 工作目录
// hintMessage: 提示信息
// interval: 显示提示信息的间隔（秒）
// 返回: 命令输出和错误
func ExecuteCommandWithHint(cmdName string, args []string, workingDir string, hintMessage string, interval time.Duration) (string, error) {
	// 启动一个goroutine来定期显示提示信息
	stop := make(chan bool)
	hintEnds := []string{"", ".", "..", "..."}
	SafeGo(func() {
		for {
			select {
			case <-stop:
				return
			default:
				time.Sleep(interval)
				PrintSpecialInfoN(hintMessage + hintEnds[time.Now().Second()%4])
			}
		}
	})

	// 执行命令
	output, err := ExecuteCommandQuietly(cmdName, args, workingDir)

	// 停止提示信息
	stop <- true

	return output, err
}
