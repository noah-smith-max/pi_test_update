package pi_main

import (
	"flag"
	"fmt"
	"os"
	"pi/internal/common"
	"pi/internal/utils"
)

// ParseCommandLineArgs 解析命令行参数并返回配置
func ParseCommandLineArgs(version string) *common.CommandLineConfig {
	// 先手动检查--help和--version等长选项
	testMode := false
	for _, arg := range os.Args {
		switch arg {
		case "--help":
			printMainHelp()
			os.Exit(0)
		case "--version":
			printVersion(version)
			os.Exit(0)
			// case "-t":
			// 	testMode = true
		}
	}
	// Debug: Explicitly show test mode status
	if testMode {
		common.Log.Infof("✅ Test mode enabled\n")
	} else {
		common.Log.Infof("❌ Test mode disabled\n")
	}
	versionFlag := flag.Bool("v", false, "Show version information")
	helpFlag := flag.Bool("h", false, "Show help information")
	// verboseFlag := flag.Bool("d", false, "Show detailed log information")
	// flag.BoolVar(verboseFlag, "debug", false, "Show detailed log information")

	// Custom Usage function
	flag.Usage = printMainHelp

	// Find the separator between positional args and option args
	// Positional args can be "detect", "build", or directory path
	var positionalArgsStart int = -1
	for i, arg := range os.Args[1:] {
		// Skip option args
		if len(arg) > 0 && arg[0] == '-' {
			continue
		}
		// Find the first positional arg
		positionalArgsStart = i + 1
		break
	}

	// Separate option args and positional args
	var flagArgs, posArgs []string
	flagArgs = append(flagArgs, os.Args[0])

	if positionalArgsStart != -1 {
		// All args before positional args are option args
		flagArgs = append(flagArgs, os.Args[1:positionalArgsStart]...)
		// Positional args include the first positional arg and all args after it (including possible option args)
		posArgs = os.Args[positionalArgsStart:]

		// Handle option args in positional args
		for i := 1; i < len(posArgs); {
			arg := posArgs[i]
			if len(arg) > 0 && arg[0] == '-' {
				// Move option args from positional args to flagArgs
				flagArgs = append(flagArgs, arg)
				// If option has value, move it too
				if i+1 < len(posArgs) && posArgs[i+1][0] != '-' {
					flagArgs = append(flagArgs, posArgs[i+1])
					i++
				}
				// Remove this option arg from posArgs
				posArgs = append(posArgs[:i], posArgs[i+1:]...)
			} else {
				i++
			}
		}
	} else {
		// No positional args, all args are option args
		flagArgs = os.Args
	}

	// Temporarily replace os.Args for parsing
	originalArgs := os.Args
	os.Args = flagArgs
	defer func() {
		os.Args = originalArgs
	}()

	// Parse command line arguments
	flag.Parse()

	// Handle verbose log parameter
	// if *verboseFlag {
	// 	common.Log.Verbose = true
	// }

	// Handle -v parameter
	if *versionFlag {
		printVersion(version)
		os.Exit(0)
	}

	// Handle -h parameter
	if *helpFlag {
		printMainHelp()
		os.Exit(0)
	}

	// If no positional args extracted manually, use flag.Args()
	if len(posArgs) == 0 {
		posArgs = flag.Args()
	}

	// Check if there are command arguments
	if len(posArgs) == 0 {
		printMainHelp()
		os.Exit(1)
	}

	dir := "."
	action := common.Default
	firstArg := posArgs[0]

	// Handle命令
	switch firstArg {
	case "detect":
		action = common.Detect
		if len(posArgs) > 1 {
			dir = posArgs[1]
		}
	case "build":
		action = common.Build
		if len(posArgs) > 1 {
			dir = posArgs[1]
		}
	default:
		// Check if it's a directory
		fileInfo, err := os.Stat(firstArg)
		if err != nil || !fileInfo.IsDir() {
			common.Log.Infof("Error: Command %s does not exist\n", firstArg)
			printMainHelp()
			os.Exit(1)
		}
		dir = firstArg
	}

	// Validate if directory exists
	if _, err := os.Stat(dir); os.IsNotExist(err) {
		common.Log.Errorf("Project path not exists")
		os.Exit(1)
	}

	// Create and return configuration
	testStep := common.TestModeConfig{
		TestStep: 1,
	}

	return &common.CommandLineConfig{
		Directory:      dir,
		Action:         action,
		TestMode:       testMode,
		TestModeConfig: testStep,
	}
}

func printMainHelp() {
	fmt.Println("Pi is a tool for downloading and configuring Mobile SDKs for projects\n")
	fmt.Println("Usage:(use '.' for current directory)")
	utils.PrintHInfo("pi detect <project_dir>", "Detect project dependencies")
	utils.PrintHInfo("pi <project_dir>", "Download and configure dependencies")
	utils.PrintHInfo("pi build <project_dir>", "Download, configure and build project")
	fmt.Println("Parameters:")
	utils.PrintHInfo("-v, --version", "Show version information")
	utils.PrintHInfo("-h, --help", "Show help information")
	//common.PrintInfo("-t, --test", "Run in test mode")
	//utils.PrintHInfo("-d, --debug", "Show debug log information")
}

func printVersion(version string) {
	fmt.Printf("Pi version: %s\n", version)
}
