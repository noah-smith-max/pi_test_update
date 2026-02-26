package flutter_main

// GetCompileSdkAndNdkByFlutterVersion gets corresponding compile_sdk and ndk versions based on 5-digit Flutter version number
// Returns: [compile_sdk, ndk], returns empty string if no ndk
// Version format explanation: e.g., 32402 represents 3.24.2, format is XX.XX.XX
func GetCompileSdkAndNdkByFlutterVersion(flutterVersion int) (string, string) {
	// Use reverse order judgment to improve efficiency, start comparing from the latest version
	sdkVersion := ""
	ndkVersion := ""
	if flutterVersion >= 33502 {
		sdkVersion = "36"
	} else if flutterVersion >= 32700 {
		sdkVersion = "35"
	} else if flutterVersion >= 31900 {
		sdkVersion = "34"
	} else if flutterVersion >= 31000 {
		sdkVersion = "33"
	} else if flutterVersion >= 21000 {
		sdkVersion = "31"
	} else if flutterVersion >= 20000 {
		sdkVersion = "30"
	} else if flutterVersion >= 12200 {
		sdkVersion = "29"
	}

	if flutterVersion >= 33802 {
		ndkVersion = "28.2.13676358" // 28.2.13676358
	} else if flutterVersion >= 33502 {
		ndkVersion = "27.0.12077973"
	} else if flutterVersion >= 32900 {
		ndkVersion = "26.3.11579264"
	} else if flutterVersion >= 31000 {
		ndkVersion = "23.1.7779620"
	} else if flutterVersion >= 30000 {
		ndkVersion = "21.1.6352462"
	}
	return sdkVersion, ndkVersion
}
