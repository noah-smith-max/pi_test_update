package common

// Platform constant definitions - correspond to runtime.GOOS return values
const (
	// PlatformWindows represents Windows platform
	PlatformWindows = "windows"
	// PlatformMac represents macOS platform
	PlatformMac = "darwin"
	// PlatformLinux represents Linux platform
	PlatformLinux = "linux"
)

// GetPlatformName gets platform name based on runtime.GOOS
// Returns:
// - string: platform name constant
func GetPlatformName(goos string) string {
	switch goos {
	case PlatformWindows:
		return PlatformWindows
	case PlatformMac:
		return PlatformMac
	case PlatformLinux:
		return PlatformLinux
	default:
		return goos
	}
}

// IsWindows checks if it's Windows platform
// Parameters:
// - goos: return value of runtime.GOOS
// Returns:
// - bool: whether it's Windows platform
func IsWindows(goos string) bool {
	return goos == PlatformWindows
}

// IsMac checks if it's macOS platform
// Parameters:
// - goos: return value of runtime.GOOS
// Returns:
// - bool: whether it's macOS platform
func IsMac(goos string) bool {
	return goos == PlatformMac
}

// IsLinux checks if it's Linux platform
// Parameters:
// - goos: return value of runtime.GOOS
// Returns:
// - bool: whether it's Linux platform
func IsLinux(goos string) bool {
	return goos == PlatformLinux
}
