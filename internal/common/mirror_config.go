package common

// MirrorConfig stores mirror source configuration information
type MirrorConfig struct {
	// MirrorSources maps types to mirror source URL lists
	MirrorSources map[string][]string `json:"mirror_sources"`
}

// GetDefaultMirrorConfig returns default mirror source configuration
func GetDefaultMirrorConfig() *MirrorConfig {
	return &MirrorConfig{
		MirrorSources: map[string][]string{
			"gradle": {
				"https://mirrors.cloud.tencent.com/gradle/",
				"https://services.gradle.org/distributions/", // Official source (usually slow in China)
				// Tencent Cloud mirror
				"https://mirrors.aliyun.com/gradle/",                                 // Alibaba Cloud mirror (faster in China)
				"https://mirrors.tuna.tsinghua.edu.cn/gradle/",                       // Tsinghua University mirror
				"https://mirror.bit.edu.cn/gradle/",                                  // Beijing Institute of Technology mirror
				"https://github.com/gradle/gradle-distributions/releases/download/v", // GitHub release source
			},
			"java8_windows": {
				"https://dragonwell.oss-cn-shanghai.aliyuncs.com/8.27.26-test-dragonwell_standard/Alibaba_Dragonwell_Standard_8.27.26_x64_windows.zip",
				"https://cdn.azul.com/zulu/bin/zulu8.90.0.19-ca-jdk8.0.472-win_i686.zip",
			},
			"java8_darwin": {
				"https://corretto.aws/downloads/resources/8.472.08.1/amazon-corretto-8.472.08.1-macosx-x64.tar.gz",
			},
			"java8_linux": {
				"https://dragonwell.oss-cn-shanghai.aliyuncs.com/8.27.26-test-dragonwell_standard/Alibaba_Dragonwell_Standard_8.27.26_x64_linux.tar.gz",
			},
			"java11_windows": {
				"https://dragonwell.oss-cn-shanghai.aliyuncs.com/11.0.28.24.6/Alibaba_Dragonwell_Standard_11.0.28.24.6_x64_windows.zip",
				"https://cdn.azul.com/zulu/bin/zulu11.84.17-ca-jdk11.0.29-win_i686.zip",
			},
			"java11_darwin": {
				"https://corretto.aws/downloads/resources/11.0.29.7.1/amazon-corretto-11.0.29.7.1-macosx-x64.tar.gz",
			},
			"java11_linux": {
				"https://dragonwell.oss-cn-shanghai.aliyuncs.com/11.0.29.25.7-test-dragonwell_standard/Alibaba_Dragonwell_Standard_11.0.29.25.7_x64_linux.tar.gz",
			},
			"java17_windows": {
				"https://corretto.aws/downloads/resources/17.0.17.10.1/amazon-corretto-17.0.17.10.1-windows-x64-jdk.zip",
			},
			"java17_darwin": {
				"https://corretto.aws/downloads/resources/17.0.17.10.1/amazon-corretto-17.0.17.10.1-macosx-x64.tar.gz",
			},
			"java17_linux": {
				"https://corretto.aws/downloads/resources/17.0.17.10.1/amazon-corretto-17.0.17.10.1-linux-x64.tar.gz",
			},
			"java21_windows": {
				"https://dragonwell.oss-cn-shanghai.aliyuncs.com/21.0.9.0.9%2B10-test-dragonwell_standard/Alibaba_Dragonwell_Standard_21.0.9.0.9.10_x64_windows.zip",
				"https://corretto.aws/downloads/resources/21.0.9.10.1/amazon-corretto-21.0.9.10.1-windows-x64-jdk.zip",
			},
			"java21_darwin": {
				"https://corretto.aws/downloads/resources/21.0.9.10.1/amazon-corretto-21.0.9.10.1-macosx-x64.tar.gz",
			},
			"java21_linux": {
				"https://dragonwell.oss-cn-shanghai.aliyuncs.com/21.0.9.0.9%2B10-test-dragonwell_standard/Alibaba_Dragonwell_Standard_21.0.9.0.9.10_x64_linux.tar.gz",
			},
			"java25_windows": {
				"https://corretto.aws/downloads/resources/25.0.1.8.1/amazon-corretto-25.0.1.8.1-windows-x64-jdk.zip",
			},
			"java25_darwin": {
				"https://corretto.aws/downloads/resources/25.0.1.8.1/amazon-corretto-25.0.1.8.1-macosx-x64.tar.gz",
			},
			"java25_linux": {
				"https://corretto.aws/downloads/resources/25.0.1.9.1/amazon-corretto-25.0.1.9.1-linux-x64.tar.gz",
			},
			"android-sdk_windows": {
				"https://mirrors.cloud.tencent.com/AndroidSDK/commandlinetools-win-13114758_latest.zip",
				"https://googledownloads.cn/android/repository/commandlinetools-win-13114758_latest.zip",
				"https://dl.google.com/android/repository/commandlinetools-win-9477386_latest.zip",
			},
			"android-sdk_darwin": {
				"https://mirrors.cloud.tencent.com/AndroidSDK/commandlinetools-mac-13114758_latest.zip",
				"https://googledownloads.cn/android/repository/commandlinetools-mac-13114758_latest.zip",
			},
			"android-sdk_linux": {
				"https://mirrors.cloud.tencent.com/AndroidSDK/commandlinetools-linux-13114758_latest.zip",
				"https://googledownloads.cn/android/repository/commandlinetools-linux-13114758_latest.zip",
				"https://dl.google.com/android/repository/commandlinetools-linux-13114758_latest.zip",
			},
		},
	}
}

// GetMirrorURLs gets mirror source URL list by type
func (m *MirrorConfig) GetMirrorURLs(sourceType string) []string {
	if urls, exists := m.MirrorSources[sourceType]; exists {
		return urls
	}
	return []string{}
}

// AddMirrorSource adds new mirror source
func (m *MirrorConfig) AddMirrorSource(sourceType, url string) {
	if _, exists := m.MirrorSources[sourceType]; !exists {
		m.MirrorSources[sourceType] = []string{}
	}
	// Avoid adding duplicate mirror sources
	for _, existingURL := range m.MirrorSources[sourceType] {
		if existingURL == url {
			return
		}
	}
	m.MirrorSources[sourceType] = append(m.MirrorSources[sourceType], url)
}

// GetFullDownloadURL generates full download URL
func GetFullDownloadURL(baseURL, fileName string) string {
	// Ensure baseURL ends with /, then append file name
	if len(baseURL) > 0 && baseURL[len(baseURL)-1] != '/' {
		baseURL += "/"
	}
	return baseURL + fileName
}
