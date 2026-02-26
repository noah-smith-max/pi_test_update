package common

import (
	"os"
	"runtime"
	"strings"
	"time"
)

func CheckIsChina() bool {
	matched := 0
	if checkTimezone() {
		matched++
	}
	if checkSystemLang() {
		matched++
	}
	if checkDateFormat() {
		matched++
	}
	return matched >= 2
}

// Feature 1: Check if timezone is UTC+8 (China Standard Time)
func checkTimezone() bool {
	_, offset := time.Unix(time.Now().Unix(), 0).Zone()
	return offset == 8*3600 // UTC+8 offset is 28800 seconds
}

// Feature 2: Check if system language contains Chinese (cross-platform, no dependencies)
func checkSystemLang() bool {
	switch runtime.GOOS {
	case "windows":
		// Windows: Check via environment variables (Chinese systems will have "zh-CN")
		lang := os.Getenv("USER_LANG") + os.Getenv("SYSTEM_LANG")
		return strings.Contains(strings.ToLower(lang), "zh")
	case "darwin": // macOS
		// macOS: Check via LANG/LC_ALL environment variables
		lang := os.Getenv("LANG") + os.Getenv("LC_ALL")
		return strings.Contains(lang, "zh_CN") || strings.Contains(lang, "zh-Hans")
	default:
		return false
	}
}

// Feature 3: Check if date format is the commonly used "year-month-day" style in China
func checkDateFormat() bool {
	now := time.Now()
	// China format: 2025-12-21, US format: 12/21/2025
	localFormatted := now.Format(time.DateOnly)
	chinaFormat := now.Format("2006-01-02")
	usFormat := now.Format("01/02/2006")

	// Match China format and not match US format
	return localFormatted == chinaFormat && localFormatted != usFormat
}
