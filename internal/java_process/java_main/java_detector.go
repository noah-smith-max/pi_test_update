package java_main

import (
	"bufio"
	"fmt"
	"os"
	"path/filepath"
	"pi/internal/common"
	"pi/internal/utils"
	"regexp"
	"strconv"
	"strings"
)

var JavaInfo common.JavaInfo
var AGPVersion string

// JavaDetect scans Java project configuration, detects project type and determines Java version
func JavaDetect(rootDir string) (common.JavaInfo, error) {
	utils.PrintSubStepInfo("Java")
	common.Log.Infof("[Log] Starting to scan Java project configuration\n")

	// Detect project type
	projectType, configFile, err := detectProjectType(rootDir)
	if err != nil {
		return JavaInfo, err
	}

	if projectType == "" {
		common.Log.Infof("[Log] No Gradle or Maven project detected\n")
		return JavaInfo, nil
	}

	common.Log.Infof("[Log] Detected project type: %s, configuration file: %s\n", projectType, configFile)

	// Extract Java version information based on project type
	JavaInfo, err = extractJavaInfo(rootDir, projectType, configFile)
	if err != nil {
		common.Log.Infof("[Log] Failed to extract Java information: %v\n", err)
		return JavaInfo, err
	}
	utils.PrintInfo("JDK", JavaInfo.Version)
	if JavaInfo.SubVersion != "" {
		utils.PrintInfo("JDK", JavaInfo.SubVersion)
	}

	return JavaInfo, nil
}

// detectProjectType detects project type (gradle or maven)
func detectProjectType(rootDir string) (string, string, error) {
	// Check if it's a Gradle project
	gradleWrapperPath := filepath.Join(rootDir, "gradle", "wrapper", "gradle-wrapper.properties")
	if _, err := os.Stat(gradleWrapperPath); err == nil {
		return "gradle", gradleWrapperPath, nil
	}

	// Check if it's a Maven project
	pomXmlPath := filepath.Join(rootDir, "pom.xml")
	if _, err := os.Stat(pomXmlPath); err == nil {
		return "maven", pomXmlPath, nil
	}

	return "", "", nil
}

// extractJavaInfo extracts Java information from configuration files
func extractJavaInfo(rootDir string, projectType string, configFile string) (common.JavaInfo, error) {
	common.Log.Infof("[Log] Starting to extract Java information from file %s\n", configFile)

	info := common.JavaInfo{
		ProjectPath: rootDir,
		ConfigFile:  configFile,
		ProjectType: projectType,
	}
	// 1. Prioritize determining JDK version based on Flutter version
	flutterVersion := common.OutputProject.Flutter.FlutterVersion
	if flutterVersion != "" {
		common.Log.Infof("[Log] Determining JDK version based on Flutter version %s\n", flutterVersion)
		info.Version = getJavaVersionByFlutterVersion(flutterVersion)
	} else if projectType == "gradle" {
		// 2. If no Flutter version information, determine based on Gradle/Android project
		// Check if it's an Android project
		isAndroid := utils.IsAndroidProject(rootDir)
		info.IsAndroid = isAndroid
		if isAndroid {
			info.Version = utils.GetJavaVersionByAGPVersion(AGPVersion)
		} else {
			common.Log.Infof("[Log] Detected Gradle project is not an Android project\n")
			// For non-Android Gradle projects, extract Java version from build.gradle
			javaVersion, err := extractJavaVersionFromGradle(rootDir, configFile)
			if err != nil {
				return info, err
			}
			info.Version = javaVersion
		}
		info.CoreFilePath = configFile // Use gradle-wrapper.properties as core file
	} else if projectType == "maven" {
		// 3. Handle Maven projects separately
		// Extract Java version from pom.xml
		javaVersion, err := extractJavaVersionFromMaven(configFile)
		if err != nil {
			return info, err
		}
		info.Version = javaVersion
		info.CoreFilePath = configFile // Use pom.xml as core file

		// Build Maven-related file name
		info.FileName = fmt.Sprintf("maven-compiler-plugin-java-%s.jar", javaVersion)
	}

	// If Java version still not determined, use default version
	if info.Version == "" {
		info.Version = "11" // Default Java 11
		common.Log.Infof("[Log] Unable to determine Java version, returning default version %s\n", info.Version)
	}

	// Save Java analysis results to JSON file
	filePath, err := utils.SaveToJSONFile(JavaInfo, utils.LogTypeJavaAnalysis)
	if err != nil {
		common.Log.Debugf("Failed to save Java analysis results: %v\n", err)
	} else {
		common.Log.Infof("Java configuration analysis results saved to: %s\n", filePath)
	}

	common.OutputProject.Java.Version = JavaInfo.Version
	if JavaInfo.Version == "17" {
		common.OutputProject.Java.SubVersion = "21"
		JavaInfo.SubVersion = "21"
	}

	common.Log.Infof("[Log] Java information extraction completed - Version: %s, Project type: %s\n", info.Version, info.ProjectType)
	return info, nil
}

// extractJavaVersionFromGradle extracts Java version from Gradle projects
func extractJavaVersionFromGradle(rootDir string, gradleWrapperPath string) (string, error) {
	// First try to extract from build.gradle or build.gradle.kts
	buildGradlePath := filepath.Join(rootDir, "build.gradle")
	buildGradleKtsPath := filepath.Join(rootDir, "build.gradle.kts")

	// Try to extract from build.gradle
	if _, err := os.Stat(buildGradlePath); err == nil {
		if version := extractJavaVersionFromBuildGradle(buildGradlePath); version != "" {
			return version, nil
		}
	}

	// Try to extract from build.gradle.kts
	if _, err := os.Stat(buildGradleKtsPath); err == nil {
		if version := extractJavaVersionFromBuildGradleKts(buildGradleKtsPath); version != "" {
			return version, nil
		}
	}

	// If not found, try to infer from gradle-wrapper.properties
	// Note: This is an approximate method, there is no strict correspondence between Gradle version and Java version
	gradleVersion := extractGradleVersionFromWrapper(gradleWrapperPath)
	if gradleVersion != "" {
		// Infer possible Java version based on Gradle version
		inferredJavaVersion := inferJavaVersionFromGradleVersion(gradleVersion)
		if inferredJavaVersion != "" {
			common.Log.Infof("[Log] Inferred Java version as %s from Gradle version %s\n", inferredJavaVersion, gradleVersion)
			return inferredJavaVersion, nil
		}
	}

	// Default return Java 11 (more commonly used version)
	common.Log.Infof("[Log] Unable to determine Java version, returning default version 11\n")
	return "11", nil
}

// extractJavaVersionFromBuildGradle extracts Java version from build.gradle
func extractJavaVersionFromBuildGradle(filePath string) string {
	file, err := os.Open(filePath)
	if err != nil {
		return ""
	}
	defer file.Close()

	// Regular expression to match Java version
	javaVersionRegex := regexp.MustCompile(`sourceCompatibility\s*=\s*('|")?(\d+(\.\d+)?)('|")?|targetCompatibility\s*=\s*('|")?(\d+(\.\d+)?)('|")?|java\s*('|")?(\d+(\.\d+)?)('|")?`)

	scanner := bufio.NewScanner(file)
	for scanner.Scan() {
		line := scanner.Text()
		matches := javaVersionRegex.FindStringSubmatch(line)
		if len(matches) > 2 {
			// Check different capture groups
			for i := 2; i <= 10; i += 4 {
				if matches[i] != "" {
					return matches[i]
				}
			}
		}
	}

	return ""
}

// extractJavaVersionFromBuildGradleKts extracts Java version from build.gradle.kts
func extractJavaVersionFromBuildGradleKts(filePath string) string {
	file, err := os.Open(filePath)
	if err != nil {
		return ""
	}
	defer file.Close()

	// Regular expression to match Java version in Kotlin DSL
	javaVersionRegex := regexp.MustCompile(`sourceCompatibility\s*=\s*JavaVersion\.VERSION_([A-Z0-9_]+)|targetCompatibility\s*=\s*JavaVersion\.VERSION_([A-Z0-9_]+)|java\s*"(\d+(\.\d+)?)"`)

	scanner := bufio.NewScanner(file)
	for scanner.Scan() {
		line := scanner.Text()
		matches := javaVersionRegex.FindStringSubmatch(line)
		if len(matches) > 1 {
			// Handle VERSION_XX_XX format
			if matches[1] != "" {
				return convertJavaVersionEnumToNumber(matches[1])
			}
			if matches[2] != "" {
				return convertJavaVersionEnumToNumber(matches[2])
			}
			// Handle direct version number
			if matches[3] != "" {
				return matches[3]
			}
		}
	}

	return ""
}

// extractJavaVersionFromMaven extracts Java version from pom.xml
func extractJavaVersionFromMaven(pomXmlPath string) (string, error) {
	file, err := os.Open(pomXmlPath)
	if err != nil {
		return "", err
	}
	defer file.Close()

	// Regular expression to match Java version in Maven pom.xml
	javaVersionRegex := regexp.MustCompile(`<source>(\d+(\.\d+)?)<\/source>|<target>(\d+(\.\d+)?)<\/target>|<maven\.compiler\.source>(\d+(\.\d+)?)<\/maven\.compiler\.source>|<maven\.compiler\.target>(\d+(\.\d+)?)<\/maven\.compiler\.target>`)

	scanner := bufio.NewScanner(file)
	for scanner.Scan() {
		line := scanner.Text()
		matches := javaVersionRegex.FindStringSubmatch(line)
		if len(matches) > 1 {
			// Check different capture groups
			for i := 1; i <= 8; i += 2 {
				if matches[i] != "" {
					return matches[i], nil
				}
			}
		}
	}

	// Default return Java 8 (commonly used version for Maven projects)
	common.Log.Infof("[Log] Unable to determine Java version from pom.xml, returning default version 8\n")
	return "8", nil
}

// extractGradleVersionFromWrapper extracts Gradle version from gradle-wrapper.properties
func extractGradleVersionFromWrapper(filePath string) string {
	file, err := os.Open(filePath)
	if err != nil {
		return ""
	}
	defer file.Close()

	// Regular expression to match Gradle version in distributionUrl
	distributionURLRegex := regexp.MustCompile(`distributionUrl=.*gradle-(\d+\.\d+\.?\d*)-`)

	scanner := bufio.NewScanner(file)
	for scanner.Scan() {
		line := scanner.Text()
		matches := distributionURLRegex.FindStringSubmatch(line)
		if len(matches) > 1 {
			return matches[1]
		}
	}

	return ""
}

// convertJavaVersionEnumToNumber converts JavaVersion.VERSION_XXX to numeric version
func convertJavaVersionEnumToNumber(enumValue string) string {
	// Mapping relationship
	versionMap := map[string]string{
		"JAVA_8":  "8",
		"JAVA_9":  "9",
		"JAVA_10": "10",
		"JAVA_11": "11",
		"JAVA_12": "12",
		"JAVA_13": "13",
		"JAVA_14": "14",
		"JAVA_15": "15",
		"JAVA_16": "16",
		"JAVA_17": "17",
		"JAVA_18": "18",
		"JAVA_19": "19",
		"JAVA_20": "20",
		"JAVA_21": "21",
		"JAVA_22": "22",
	}

	if version, exists := versionMap[enumValue]; exists {
		return version
	}

	// Try to extract numbers
	numRegex := regexp.MustCompile(`(\d+)`)
	matches := numRegex.FindStringSubmatch(enumValue)
	if len(matches) > 1 {
		return matches[1]
	}

	return ""
}

// getJavaVersionByFlutterVersion gets recommended JDK version based on Flutter version
// Reference: User-provided correspondence table
func getJavaVersionByFlutterVersion(flutterVersion string) string {
	// Extract major version, e.g., extract "3.19" from "3.19.6"
	parts := strings.Split(flutterVersion, ".")
	if len(parts) < 2 {
		common.Log.Infof("[Log] Flutter version format is incorrect: %s\n", flutterVersion)
		return ""
	}
	majorVersion := parts[0] + "." + parts[1]

	// Convert to float for comparison
	versionNum, err := strconv.ParseFloat(majorVersion, 64)
	if err != nil {
		common.Log.Infof("[Log] Unable to parse Flutter version: %s\n", majorVersion)
		return ""
	}

	// Determine JDK version based on user-provided correspondence table
	if versionNum >= 3.22 {
		return "17" // Flutter 3.22.x and above recommend JDK 21
	} else if versionNum >= 3.19 && versionNum < 3.22 {
		return "17" // Flutter 3.19.x recommends JDK 17
	} else if versionNum >= 3.10 && versionNum < 3.19 {
		return "17" // Flutter 3.10.x-3.16.x recommends JDK 17
	} else if versionNum >= 3.0 && versionNum < 3.10 {
		return "11" // Flutter 3.0.x-3.7.x recommends JDK 11
	} else if versionNum < 3.0 {
		return "8" // Flutter 2.x.x recommends JDK 8/11
	}

	return "" // Default return empty, handled by subsequent logic
}

// inferJavaVersionFromGradleVersion infers Java version based on Gradle version (for non-Android projects)
func inferJavaVersionFromGradleVersion(gradleVersion string) string {
	// Simplified correspondence between Gradle version and Java version
	if strings.HasPrefix(gradleVersion, "8.") {
		return "11" // Gradle 8.x minimum requires Java 11
	} else if strings.HasPrefix(gradleVersion, "7.") {
		return "8" // Gradle 7.x minimum requires Java 8
	} else if strings.HasPrefix(gradleVersion, "6.") {
		return "8" // Gradle 6.x minimum requires Java 8
	}

	return ""
}
