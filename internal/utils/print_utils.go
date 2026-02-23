package utils

import (
	"fmt"
	"os"
	"strings"

	"pi/internal/common"
)

// PrintEnvironmentVariableCommands prints environment variable setup commands
// paths: list of paths to add to PATH
func PrintEnvironmentVariableCommands(paths []string) {
	if len(paths) == 0 {
		return
	}

	common.Log.Infof("\n=== Environment Variable Setup Commands ===")
	if strings.Contains(strings.ToLower(os.Getenv("OS")), "windows") {
		// Windows system commands
		// Put new paths at the beginning of PATH to ensure priority
		// Use environment variable reference to avoid displaying long PATH content in commands
		// Command Prompt (CMD) format - use raw string output to avoid escape issues
		cmd := "set PATH="
		for _, p := range paths {
			cmd += p + ";"
		}
		// In Go strings, % doesn't need special escaping, directly outputting %% will cause printing errors
		cmd += "%PATH%"

		// PowerShell format
		ps_cmd := "$env:PATH = \""
		for _, p := range paths {
			ps_cmd += p + ";"
		}
		ps_cmd += "$env:PATH\""

		common.Log.Infof("\nWindows system, please copy and execute the following commands to set temporary environment variables:\n")
		common.Log.Infof("Command Prompt (CMD) format:\n\n")
		// Use Print instead of Info to avoid formatting issues
		fmt.Println(cmd)
		common.Log.Infof("\nPowerShell format:\n\n")
		fmt.Println(ps_cmd)
		common.Log.Infof("\nWindows permanent setup command:")
		// Windows permanent setup command
		setx_cmd := "setx PATH \""
		for _, p := range paths {
			setx_cmd += p + ";"
		}
		setx_cmd += "%PATH%\" /M"

		// PowerShell permanent setup command
		ps_setx_cmd := "$currentPath = [Environment]::GetEnvironmentVariable('PATH', 'Machine'); [Environment]::SetEnvironmentVariable('PATH', \""
		for _, p := range paths {
			ps_setx_cmd += p + ";"
		}
		ps_setx_cmd += "$currentPath\", 'Machine')"

		common.Log.Infof("\nCommand Prompt (CMD) format:\n\n")
		fmt.Println(setx_cmd)
		common.Log.Infof("\nPowerShell format:\n\n")
		fmt.Println(ps_setx_cmd)

	} else {
		// Linux/Mac system commands
		// Put new paths at the beginning of PATH to ensure priority
		// Use environment variable reference to avoid displaying long PATH content in commands
		cmd := "export PATH="
		for i, p := range paths {
			if i > 0 {
				cmd += ":"
			}
			cmd += p
		}
		if len(paths) > 0 {
			cmd += ":$PATH"
		} else {
			cmd += "$PATH"
		}
		common.Log.Infof("\nLinux/Mac system, please copy and execute the following command to set temporary environment variables:\n\n")
		fmt.Println(cmd)
		common.Log.Infof("\n\nCommand to add to configuration file for permanent effect:")
		fmt.Println("echo '" + cmd + "' >> ~/.bashrc && source ~/.bashrc")
		common.Log.Infof("or")
		fmt.Println("echo '" + cmd + "' >> ~/.zshrc && source ~/.zshrc")
	}
	common.Log.Infof("\n=== End of Environment Variable Setup Commands ===\n")
}
