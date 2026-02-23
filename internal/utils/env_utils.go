package utils

import (
	"path/filepath"
	"runtime"
	"strings"

	"pi/internal/common"
)

func AddFlutterHomeToCmdExtra(path string) {
	AddHomeToCmdExtra(common.FlutterHomeEnv, path)
}
func AddAndroidHomeToCmdExtra(path string) {
	AddHomeToCmdExtra(common.AndroidHome, path)
}
func AddJavaHomeToCmdExtra(path string) {
	AddHomeToCmdExtra(common.JAVA_HOME, path)
}
func AddHomeToCmdExtra(name, path string) {
	path = filepath.Clean(path)
	if path != "" {
		// Unify path separators to Windows standard backslashes (only for file paths, not affecting URLs)
		if !strings.HasPrefix(strings.ToLower(path), "http://") && !strings.HasPrefix(strings.ToLower(path), "https://") {
			if runtime.GOOS == "windows" {
				path = strings.ReplaceAll(path, "/", "\\")
			} else {
				path = strings.ReplaceAll(path, "\\", "/")
			}
		}
		common.CmdExtra[name] = path
	}
}
