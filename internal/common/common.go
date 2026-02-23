package common

import "time"

// CommandLineConfig stores command line configuration information
type CommandLineConfig struct {
	Directory      string
	AnalysisType   string
	Action         ActionType
	TestMode       bool // Test mode flag
	TestModeConfig TestModeConfig
}

type TestModeConfig struct {
	TestStep int
}

const ClearLine = "\r\x1B[K"

type ActionType int

const (
	Detect  ActionType = 0 // 2
	Default ActionType = 1 // 0
	Build   ActionType = 2 // 1
)

// AnalysisType constants
const (
	AnalysisTypeAll    = "all"
	AnalysisTypeGradle = "gradle"
	AnalysisTypeJava   = "java"
)

// Update component type constants
const (
	UpdateComponentMain       = "main"
	UpdateComponentUpdateInfo = "update_info"
)

// Global configuration instances
var OutputProject OutputProjectType
var CmdExtra map[string]string = make(map[string]string)
var ExtraPath map[string]string = make(map[string]string)
var ExtraPathToRemove map[string]string = make(map[string]string)
var ExtraInfo map[string]string = make(map[string]string) // from process

type ProcessResult struct {
	Type      ProjectType
	Result    string
	Paths     []string
	ExtraInfo map[string]string
}

type ProjectInfo struct {
	Info    []ProjectType
	DirInfo map[ProjectType]string
}

type ProjectType string

// Define enum values using iota (incrementing from 0)
const (
	Android ProjectType = "Android" // 0
	Flutter ProjectType = "Flutter" // 2
	Java    ProjectType = "Java"
	Other   ProjectType = "Other" // 3
)

type GradleInfo struct {
	Version         string `json:"version"`
	DistributionURL string `json:"distribution_url,omitempty"` // Original distributionUrl
	DownloadURL     string `json:"download_url,omitempty"`     // URL used for actual download
	FileName        string `json:"filename,omitempty"`
}

type GradleInstallationStatus struct {
	Version          string `json:"version"`
	IsInstalled      bool   `json:"is_installed"`
	InstallationPath string `json:"installation_path,omitempty"`
	DistributionURL  string `json:"distribution_url,omitempty"`
	FileName         string `json:"filename,omitempty"`
	DownloadURL      string `json:"download_url,omitempty"` // URL used for actual download
	DownloadPath     string `json:"download_path,omitempty"`
	Downloaded       bool   `json:"downloaded"`
	Timestamp        string `json:"timestamp"` // true means need download, false means no need download
}

// JavaInfo stores Java configuration information
type JavaInfo struct {
	ProjectPath  string `json:"project_path,omitempty"`
	Version      string `json:"version"`                  // Java version
	SubVersion   string `json:"sub_version,omitempty"`    // Java sub-version
	ConfigFile   string `json:"config_file,omitempty"`    // Configuration file path
	CoreFilePath string `json:"core_file_path,omitempty"` // Core file path
	FileName     string `json:"filename,omitempty"`       // File name
	DownloadURL  string `json:"download_url,omitempty"`   // Download URL
	ProjectType  string `json:"project_type,omitempty"`   // Project type: gradle or maven
	IsAndroid    bool   `json:"is_android,omitempty"`     // Whether it's an Android project
}

type DownloadTask struct {
	FileName      string
	DownloadPath  string
	DownloadUrls  []string
	ComponentName string
	Version       string
}

// ProxyInfo contains proxy information
type ProxyInfo struct {
	Address  string
	IsActive bool
}

// Global proxy information instance
var GlobalProxyInfo ProxyInfo
var StartTime time.Time
var IsMain bool

// MissingComponent defines the structure of missing components
type MissingComponent struct {
	Type    ComponentType `json:"type"`
	Version string        `json:"version"`
}

// BuildToolRequirement defines the build-tools and platforms information required by the project
type BuildToolRequirement struct {
	SubPath           string            `json:"sub_path,omitempty"`
	BuildToolsVersion string            `json:"build_tools_version"`
	PlatformVersion   string            `json:"platform_version"`
	Extras            map[string]string `json:"extras,omitempty"`
	NDKVersion        string            `json:"ndk_version,omitempty"`
	CMakeVersion      string            `json:"cmake_version,omitempty"`
	AGPVersion        string            `json:"agp_version,omitempty"`
	JavaVersion       string            `json:"java_version,omitempty"`
	KotlinVersion     string            `json:"kotlin_version,omitempty"`
}

type FlutterDectectResult struct {
	FlutterVersion    string `json:"flutter_version"`
	MaxFlutterVersion string `json:"max_flutter_version"`
	GardleVersion     string `json:"gradle_version"`
	APGVersion        string `json:"apg_version,omitempty"`
	KotlinVersion     string `json:"kotlin_version,omitempty"`
	ProcessResult     string `json:"process_result,omitempty"` // Process result
}

// Contains checks if the ProjectType slice contains a specific ProjectType value
func Contains(slice []ProjectType, item ProjectType) bool {
	for _, s := range slice {
		if s == item {
			return true
		}
	}
	return false
}

// Brief project dependencies
type OutputFlutter struct {
	// Version dependencies
	FlutterVersion string `json:"flutter_version"`
	AndroidDir     string `json:"android_dir,omitempty"`
	IOSDir         string `json:"ios_dir,omitempty"`
	IsLibrary      bool   `json:"is_library,omitempty"`
	MelosVersion   string `json:"melos_version,omitempty"`
	Dir            string `json:"dir,omitempty"`
	NeedCheck      bool   `json:"need_check,omitempty"`
}

type OutputAndroidItem struct {
	ItemPath          string `json:"item_path,omitempty"`
	BuildToolsVersion string `json:"build_tools_version,omitempty"`
	PlatformVersion   string `json:"platform_version,omitempty"`
	KotlinVersion     string `json:"kotlin_version,omitempty"`
	NDKVersion        string `json:"ndk_version,omitempty"`
	CMakeVersion      string `json:"cmake_version,omitempty"`
	// Download URL (provided when download is needed)
	// Installation directory
}

type OutputJava struct {
	Version    string `json:"version"`
	SubVersion string `json:"sub_version,omitempty"`
}

// GoDir defines the key for Go directory
const GoDir = "go_dir"
const GoApplication = "go_application"
const GoLibrary = "go_library"

// ExampleDir defines the example directory name
const ExampleDir = "example"

// GradleVersionKey defines the key name for Gradle version in ExtraInfo
const GradleVersionKey = "gradleVersion"

// SettingsGradleKtsFile defines the settings.gradle.kts file name
const SettingsGradleKtsFile = "settings.gradle.kts"

// SettingsGradleFile defines the settings.gradle file name
const SettingsGradleFile = "settings.gradle"

// DefaultAndroidModule defines the default module name for Android projects
const DefaultAndroidModule = "app"

// GoRequirement defines the requirement information for Go projects
type GoRequirement struct {
	GoVersion    string `json:"go_version"`
	ModulePath   string `json:"module_path,omitempty"`
	ProjectType  string `json:"project_type,omitempty"`
	NeedGCC      bool   `json:"need_gcc,omitempty"`      // Whether GCC support is needed
	NeedBazel    bool   `json:"need_bazel,omitempty"`    // Whether Bazel support is needed
	BazelVersion string `json:"bazel_version,omitempty"` // Bazel version, latest when not found
}

// GoInfo defines the information for Go projects
type GoInfo struct {
	GoVersion   string      `json:"go_version"`
	ModulePath  string      `json:"module_path,omitempty"`
	ProjectType ProjectType `json:"project_type,omitempty"`
	ProjectPath string      `json:"project_path,omitempty"`
	MainGoFile  string      `json:"main_go_file,omitempty"`
	GoRoot      string      `json:"go_root,omitempty"`
	GoBin       string      `json:"go_bin,omitempty"`
}

// NodejsRequirement defines the requirement information for Node.js projects
type NodejsRequirement struct {
	NodeVersion           string   `json:"node_version"`
	PackageManager        string   `json:"package_manager"`         // npm, pnpm, yarn
	BuildManager          string   `json:"build_manager,omitempty"` // gulp, webpack, rollup, vite
	PackageManagerVersion string   `json:"package_manager_version"` // Package manager version
	ProjectType           string   `json:"project_type,omitempty"`
	DevCommand            string   `json:"dev_command,omitempty"`        // Development command
	BuildCommand          string   `json:"build_command,omitempty"`      // Build command
	BuildCommandArgs      []string `json:"build_command_args,omitempty"` // Build command arguments
	DevURL                string   `json:"dev_url,omitempty"`            // Development server URL
	ModuleType            string   `json:"module_type,omitempty"`        // Module type: commonjs, esmodule
	NeedBuild             bool     `json:"need_build"`                   // Whether build is needed
	IsLibraryProject      bool     `json:"is_library_project"`           // Whether it's a library project
	IsCLI                 bool     `json:"is_cli"`                       // Whether it's a CLI project
	ExampleDir            string   `json:"example_dir,omitempty"`        // Example directory
	ExampleFile           string   `json:"example_file,omitempty"`       // Example file
	BuildTool             string   `json:"build_tool"`                   // Whether examples directory exists
}

// NodejsInfo defines the information for Node.js projects
type NodejsInfo struct {
	NodeVersion           string `json:"node_version"`
	PackageManager        string `json:"package_manager"`
	PackageManagerVersion string `json:"package_manager_version"`
	ProjectType           string `json:"project_type,omitempty"`
	ProjectPath           string `json:"project_path,omitempty"`
	PackageJsonPath       string `json:"package_json_path,omitempty"`
	NodePath              string `json:"node_path,omitempty"`
	RunCommand            string `json:"dev_command,omitempty"`
	BuildCommand          string `json:"build_command,omitempty"`
	DevURL                string `json:"dev_url,omitempty"`
	ModuleType            string `json:"module_type,omitempty"`  // Module type: commonjs, esmodule
	NeedBuild             bool   `json:"need_build"`             // Whether build is needed
	ExampleDir            string `json:"example_dir,omitempty"`  // Example directory
	ExampleFile           string `json:"example_file,omitempty"` // Example file
	IsLibraryProject      bool   `json:"is_library_project"`     // Whether it's a library project
	IsCLI                 bool   `json:"is_cli"`                 // Whether it's a CLI project
	BuildTool             string `json:"build_tool"`
}

// GoVersionInfo defines Go version information
type GoVersionInfo struct {
	Version    string `json:"version"`
	Downloaded bool   `json:"downloaded"`
	Path       string `json:"path,omitempty"`
}

type OutputProjectType struct {
	ProjectPath string        `json:"project_path,omitempty"`
	Flutter     OutputFlutter `json:"flutter,omitempty"`
	Android     OutputAndroid `json:"android,omitempty"`
	Java        OutputJava    `json:"java,omitempty"`
	Xcode       *XcodeInfo    `json:"xcode,omitempty"`
	Go          *GoInfo       `json:"go,omitempty"`
	Nodejs      *NodejsInfo   `json:"nodejs,omitempty"`
}

type OutputAndroid struct {
	GradleInfo          GradleInfo          `json:"gradle_info"`
	SDKPath             string              `json:"sdk_path,omitempty"`
	AGPVersion          string              `json:"agp_version,omitempty"`
	JavaVersion         string              `json:"java_version,omitempty"`
	AndroidItem         []OutputAndroidItem `json:"android_item,omitempty"`
	Modules             []string            `json:"modules,omitempty"`
	NDKNeedReConfig     bool                `json:"ndk_need_re_config,omitempty"`
	NDKConfigPath       string              `json:"ndk_config_path,omitempty"`
	AndroidExtra        AndroidExtra        `json:"android_extra,omitempty"`
	CompileSdkFromOther bool                `json:"compile_sdk_from_other,omitempty"`
	NDKFromOther        bool                `json:"ndk_from_other,omitempty"`
}

type AndroidExtra struct {
	MikepenzVersion string `json:"mikepenz_version,omitempty"`
}

type ExtraData struct {
	Key   string `json:"Key,omitempty"`
	Value string `json:"Value,omitempty"`
}