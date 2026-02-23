package common

var IsPureFlutter = false

const (
	FlutterHomeEnv = "FLUTTER_HOME"
	// Key name for Flutter SDK path in VSCode settings
	FlutterSdkKey = "flutter.sdk"
	// Key name for Dart Flutter SDK path in VSCode settings
	DartFlutterSdkPathKey = "dart.flutterSdkPath"
	FlutterYamlFile       = "pubspec.yaml"
	FlutterAndroidDir     = "android"

	PackageFlutterLints = "flutter_lints"
	PackageWeb          = "web"
	PackageSharedP      = "shared_preferences"
)

// FlutterInfo stores Flutter configuration information
type FlutterInfo struct {
	ProjectPath    string `json:"project_path"`
	DartVersion    string `json:"version"`
	FlutterVersion string `json:"flutter_version"`
	// Android build tool version information
	GradleVersion              string `json:"gradle_version"`
	AndroidGradlePluginVersion string `json:"android_gradle_plugin_version"`
	KotlinGradlePluginVersion  string `json:"kotlin_gradle_plugin_version"`
}

// FlutterInstallationStatus stores Flutter installation status
type FlutterInstallationStatus struct {
	Version          string `json:"version"`
	IsInstalled      bool   `json:"is_installed"`
	InstallationPath string `json:"installation_path"`
	NeedPath         bool   `json:"need_path"`
	DownloadPath     string `json:"download_path"`
}
