package common

const (
	AndroidHome             = "ANDROID_HOME"
	AndroidSdk              = "ANDROID_SDK"
	AndroidAdbPath          = "ANDROID_ADB_PATH"
	AndroidGradleProperties = "gradle.properties"
	KeyCompileSdk           = "compileSdk"
	KeyCompileVersion       = "compileSdkVersion"
	KeyBuildToolsVersion    = "buildToolsVersion"
	KeyAGPVersion           = "agpVersion"
	KeyDistributionURL      = "distributionUrl"
	KeyVSCodeJavaSettings   = "java.jdt.ls.java.home"
)

// SDKInfo stores Android SDK related information
type SDKInfo struct {
	ProjectPath string `json:"project_path,omitempty"`
	APIVersion  string `json:"api_version,omitempty"`
	FileName    string `json:"filename,omitempty"`
	DownloadURL string `json:"download_url,omitempty"`
	SDKPath     string `json:"sdk_path,omitempty"`
}

// SDKInstallationStatus stores SDK installation status
type SDKInstallationStatus struct {
	Version          string `json:"version"`
	FileName         string `json:"filename"`
	DownloadURL      string `json:"download_url"`
	IsInstalled      bool   `json:"is_installed"`
	InstallationPath string `json:"installation_path"`
	DownloadPath     string `json:"download_path"`
}

type AndroidBuildType string

const (
	FlutterAndAndroid AndroidBuildType = "FlutterAndAndroid"
	Normal            AndroidBuildType = "normal"
)
