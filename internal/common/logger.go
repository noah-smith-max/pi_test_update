package common

import (
	"fmt"
	"pi/configs"
)

var Log Logger = Logger{Verbose: configs.Verbose}

// Logger helper class for log and output processing
type Logger struct {
	Verbose bool
}

// NewLogger creates a new logger
func NewLogger(verbose bool) *Logger {
	return &Logger{
		Verbose: verbose,
	}
}

// Debugf formats and outputs debug log (only shown in verbose mode)
func (l *Logger) Debugf(format string, args ...interface{}) {
	if l.Verbose {
		fmt.Printf("Debug: "+format+"\n", args...)
	}
}

// Infof formats and outputs information log
func (l *Logger) Infof(format string, args ...interface{}) {
	if l.Verbose {
		fmt.Printf(format+"\n", args...)
	}
}

// Warningf formats and outputs warning log
func (l *Logger) Warningf(format string, args ...interface{}) {
	if l.Verbose {
		fmt.Printf("Warning: "+format+"\n", args...)
	}
}

// Errorf formats and outputs error log
func (l *Logger) Errorf(format string, args ...interface{}) {
	// if l.Verbose {
	fmt.Printf("Error: "+format+"\n", args...)
	// }
}

// PrintSectionTitle prints section title
func (l *Logger) PrintSectionTitle(title string) {
	if l.Verbose {
		fmt.Println("[", title, "]")
		fmt.Println("----------------------------------------")
	}
}
