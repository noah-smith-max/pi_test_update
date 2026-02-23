package utils

import (
	"fmt"
	"pi/internal/common"
	"runtime"
	"time"
)

// SafeGo safely starts a goroutine and automatically captures and handles panics
func SafeGo(fn func()) {
	if shutdownChan == nil {
		InitSafeGo()
	}
	go func() {
		defer RecoverFromPanic()
		fn() // Execute actual task
	}()
}

// RecoverFromPanic is a general panic recovery handler function
// Can be used in any defer statement
func RecoverFromPanic() {
	if r := recover(); r != nil {
		errorMsg := fmt.Sprintf("%v", r)
		common.Log.Errorf("Program crashed: %v\n", r)

		// Record stack information
		buf := make([]byte, 4096)
		n := runtime.Stack(buf, false)
		common.Log.Errorf("Stack information: %s\n", string(buf[:n]))
		// Upload error information
		err := TrackError(errorMsg, string(buf[:n]))
		if err != nil {
			common.Log.Errorf("Failed to upload error, saving locally: %v\n", err)
			SaveErrorLocally(errorMsg)
		}
		if !IsRelease {
			if !isMain() {
				SendErrorMessage(fmt.Sprintf("Subprocess exited abnormally: %v", r))
				time.Sleep(100 * time.Millisecond)
			}
			shutdownOnce.Do(func() {
				if shutdownChan != nil {
					close(shutdownChan)
				}
			})

		}
	}
}
