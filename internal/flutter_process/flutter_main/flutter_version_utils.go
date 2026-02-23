package flutter_main

// GetCompileSdkAndNdkByFlutterVersion 根据5位数的Flutter版本号获取对应的compile_sdk和ndk版本
// 返回值: [compile_sdk, ndk]，如果没有ndk则返回空字符串
// 版本号格式说明：例如 32402 表示 3.24.2，数字格式为 XX.XX.XX
func GetCompileSdkAndNdkByFlutterVersion(flutterVersion int) (string, string) {
	// 使用倒序判断提高效率，从最新版本开始比较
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
