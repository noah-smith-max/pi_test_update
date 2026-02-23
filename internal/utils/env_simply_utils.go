package utils

import (
	"os"
	"runtime"
)

func AddToPathEnv(pathToAdd string) {
	currentPath := os.Getenv("PATH")
	var newPath string
	if runtime.GOOS == "windows" {
		newPath = pathToAdd + ";" + currentPath
		os.Setenv("PATH", newPath)
	} else {
		newPath = pathToAdd + ":" + currentPath
		os.Setenv("PATH", newPath)
	}
}
