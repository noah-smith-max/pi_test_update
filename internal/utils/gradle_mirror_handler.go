package utils

import (
	"fmt"
	"os"
	"pi/internal/common"
	"regexp"
	"strings"
)

// AliYunMirrorUrls Alibaba Cloud mirror URL list
var AliYunMirrorUrls = []string{
	"https://maven.aliyun.com/repository/google",
	"https://maven.aliyun.com/repository/public",
	"https://maven.aliyun.com/repository/gradle-plugin",
}

// ProcessGradleMirror processes Gradle files, checks and adds Alibaba Cloud mirrors and unified compileSdkVersion configuration
// ProcessGradleMirror processes Gradle files, checks and adds Alibaba Cloud mirrors
func ProcessGradleMirror(filePath, compileSdkVersion string, overwrite, needConf bool) ([]GradleReplaceFile, error) {
	common.Log.Infof("Starting to process Gradle file: %s\n", filePath)
	var result []GradleReplaceFile

	// Check if file exists
	if _, err := os.Stat(filePath); os.IsNotExist(err) {
		return nil, fmt.Errorf("file does not exist: %s", filePath)
	}
	// First check if the file already contains all required mirrors
	hasMirrors, err := IsGradleFileWithMirrors(filePath)
	if err != nil {
		return nil, fmt.Errorf("failed to check mirrors: %v", err)
	}

	if hasMirrors && !needConf {
		common.Log.Infof("Gradle file does not need update, already contains necessary mirror settings: %s\n", filePath)
		return nil, nil
	}
	content, err := os.ReadFile(filePath)
	if err != nil {
		return nil, fmt.Errorf("failed to read file: %v", err)
	}

	contentStr := string(content)
	// Get filename
	filename := filePath
	if idx := strings.LastIndex(filePath, "\\"); idx != -1 {
		filename = filePath[idx+1:]
	}
	changed := false
	if strings.HasSuffix(strings.ToLower(filePath), ".gradle.kts") {
		if !hasMirrors {
			changed = true
			_, contentStr = processKotlinGradleFile(contentStr)
		}
		if needConf && (filename == "build.gradle.kts") {
			updatedContent, hasChanged := AddUnifiedCompileSdkConfigKts(contentStr, compileSdkVersion)
			if hasChanged {
				contentStr = updatedContent
				changed = true
			}
		}
	} else {
		if !hasMirrors {
			changed = true
			_, contentStr = processGroovyGradleFile(contentStr)
		}
		if needConf && (filename == "build.gradle") {
			updatedContent, hasChanged := AddUnifiedCompileSdkConfigGroovy(contentStr, compileSdkVersion)
			if hasChanged {
				contentStr = updatedContent
				changed = true
			}
		}
	}
	if !changed {
		common.Log.Infof("Gradle file does not need update, already contains necessary mirror settings: %s\n", filePath)
		return nil, nil
	}

	// Determine output file path
	outputPath := filePath
	if !overwrite {
		// Add "recommended_" prefix to original filename
		dir := ""
		filename := filePath
		if idx := strings.LastIndex(filePath, "\\"); idx != -1 {
			dir = filePath[:idx+1]
			filename = filePath[idx+1:]
		}
		outputPath = dir + "pi_" + filename
		common.Log.Infof("Will generate Gradle recommended file: %s\n", outputPath)
	}

	// Write file
	err = os.WriteFile(outputPath, []byte(contentStr), 0644)
	if err != nil {
		return nil, fmt.Errorf("failed to write file: %v", err)
	}
	common.Log.Infof("Gradle file has been updated: %s\n", outputPath)

	// Create GradleReplaceFile and add to result
	if !overwrite {
		replaceFile := GradleReplaceFile{
			OriginalPath:    filePath,
			RecommendedPath: outputPath,
		}
		result = append(result, replaceFile)
	}

	return result, nil
}

// processKotlinGradleFile processes Kotlin DSL format Gradle files, only adds mirrors if repositories block already exists
func processKotlinGradleFile(content string) (bool, string) {
	// Check if all required mirrors already exist
	allMirrorsExist := true
	for _, mirrorURL := range AliYunMirrorUrls {
		regexPattern := fmt.Sprintf(`maven\(url\s*=\s*["']%s["']\)`, regexp.QuoteMeta(mirrorURL))
		regex := regexp.MustCompile(regexPattern)
		if !regex.MatchString(content) {
			allMirrorsExist = false
			break
		}
	}

	if allMirrorsExist {
		return false, content
	}

	// Find start and end positions of subprojects block
	subprojectsStart := strings.Index(content, "subprojects {")
	if subprojectsStart == -1 {
		// No subprojects block found, return unmodified state
		return false, content
	}

	// Find end position of subprojects block
	blockDepth := 1
	subprojectsEnd := subprojectsStart + len("subprojects {")
	for i := subprojectsEnd; i < len(content); i++ {
		if content[i] == '{' {
			blockDepth++
		} else if content[i] == '}' {
			blockDepth--
			if blockDepth == 0 {
				subprojectsEnd = i + 1
				break
			}
		}
	}

	// Extract subprojects block content
	subprojectsContent := content[subprojectsStart:subprojectsEnd]

	// Find repositories block within subprojects block
	repositoriesStart := strings.Index(subprojectsContent, "repositories {")
	if repositoriesStart == -1 {
		// No repositories block found, return unmodified state
		return false, content
	}

	// Find end position of repositories block
	blockDepth = 1
	repositoriesEnd := repositoriesStart + len("repositories {")
	for i := repositoriesEnd; i < len(subprojectsContent); i++ {
		if subprojectsContent[i] == '{' {
			blockDepth++
		} else if subprojectsContent[i] == '}' {
			blockDepth--
			if blockDepth == 0 {
				repositoriesEnd = i
				break
			}
		}
	}

	// Extract repositories block content
	repositoriesContent := subprojectsContent[repositoriesStart:repositoriesEnd]

	// Check if repositories block is missing mirrors
	mirrorsAdded := false
	newRepositoriesContent := "repositories {"

	// Add Aliyun mirrors
	for _, mirrorURL := range AliYunMirrorUrls {
		mirrorLine := fmt.Sprintf("        maven(url = \"%s\")", mirrorURL)
		regexPattern := fmt.Sprintf(`maven\(url\s*=\s*["']%s["']\)`, regexp.QuoteMeta(mirrorURL))
		regex := regexp.MustCompile(regexPattern)
		if !regex.MatchString(repositoriesContent) {
			newRepositoriesContent += "\n" + mirrorLine
			mirrorsAdded = true
		}
	}

	// Add original content
	originalContent := strings.TrimSpace(repositoriesContent[len("repositories {"):])
	if originalContent != "" {
		newRepositoriesContent += "\n"
		// Preserve indentation of original content
		lines := strings.Split(originalContent, "\n")
		for _, line := range lines {
			trimmed := strings.TrimSpace(line)
			if trimmed != "" {
				newRepositoriesContent += "        " + trimmed + "\n"
			}
		}
	}

	newRepositoriesContent += "    }"

	// If mirrors were added, update content
	if mirrorsAdded {
		updatedSubprojectsContent := subprojectsContent[:repositoriesStart] + newRepositoriesContent + subprojectsContent[repositoriesEnd:]
		updatedContent := content[:subprojectsStart] + updatedSubprojectsContent + content[subprojectsEnd:]
		return true, updatedContent
	}

	// If no changes were made, return unmodified state
	return false, content
}

// processGroovyGradleFile processes Groovy DSL format Gradle files, only adds mirrors if repositories block already exists
func processGroovyGradleFile(content string) (bool, string) {
	// Check if all required mirrors already exist
	allMirrorsExist := true
	for _, mirrorURL := range AliYunMirrorUrls {
		regexPattern := fmt.Sprintf(`maven\s*{\s*url\s*[=]?\s*['"]%s['"]\s*}`, regexp.QuoteMeta(mirrorURL))
		regex := regexp.MustCompile(regexPattern)
		if !regex.MatchString(content) {
			allMirrorsExist = false
			break
		}
	}

	if allMirrorsExist {
		return false, content
	}

	// Find start and end positions of subprojects block
	subprojectsStart := strings.Index(content, "subprojects {")
	if subprojectsStart == -1 {
		// No subprojects block found, return unmodified state
		return false, content
	}

	// Find end position of subprojects block
	blockDepth := 1
	subprojectsEnd := subprojectsStart + len("subprojects {")
	for i := subprojectsEnd; i < len(content); i++ {
		if content[i] == '{' {
			blockDepth++
		} else if content[i] == '}' {
			blockDepth--
			if blockDepth == 0 {
				subprojectsEnd = i + 1
				break
			}
		}
	}

	// Extract subprojects block content
	subprojectsContent := content[subprojectsStart:subprojectsEnd]

	// Find positions of all repositories blocks
	var repositoriesBlocks []struct {
		start int
		end   int
	}

	// Find all repositories blocks
	pos := 0
	for {
		repoStart := strings.Index(subprojectsContent[pos:], "repositories {")
		if repoStart == -1 {
			break
		}
		repoStart += pos

		// Find end position of repositories block
		blockDepth = 1
		repoEnd := repoStart + len("repositories {")
		for i := repoEnd; i < len(subprojectsContent); i++ {
			if subprojectsContent[i] == '{' {
				blockDepth++
			} else if subprojectsContent[i] == '}' {
				blockDepth--
				if blockDepth == 0 {
					repoEnd = i
					break
				}
			}
		}

		repositoriesBlocks = append(repositoriesBlocks, struct {
			start int
			end   int
		}{start: repoStart, end: repoEnd})

		pos = repoEnd + 1
	}

	// Process all repositories blocks
	updatedSubprojectsContent := subprojectsContent
	offset := 0
	for _, block := range repositoriesBlocks {
		// Extract repositories block content
		repositoriesContent := updatedSubprojectsContent[block.start+offset : block.end+offset]

		// Check if repositories block is missing mirrors
		mirrorsAdded := false
		newRepositoriesContent := "repositories {"

		// Add Aliyun mirrors
		for _, mirrorURL := range AliYunMirrorUrls {
			mirrorLine := fmt.Sprintf("        maven { url '%s' }", mirrorURL)
			regexPattern := fmt.Sprintf(`maven\s*{\s*url\s*[=]?\s*['"]%s['"]\s*}`, regexp.QuoteMeta(mirrorURL))
			regex := regexp.MustCompile(regexPattern)
			if !regex.MatchString(repositoriesContent) {
				newRepositoriesContent += "\n" + mirrorLine
				mirrorsAdded = true
			}
		}

		// Add original content
		originalContent := strings.TrimSpace(repositoriesContent[len("repositories {"):])
		if originalContent != "" {
			newRepositoriesContent += "\n"
			// Preserve indentation of original content
			lines := strings.Split(originalContent, "\n")
			for _, line := range lines {
				trimmed := strings.TrimSpace(line)
				if trimmed != "" {
					newRepositoriesContent += "        " + trimmed + "\n"
				}
			}
		}

		newRepositoriesContent += "    }"

		// If mirrors were added, update content
		if mirrorsAdded {
			updatedSubprojectsContent = updatedSubprojectsContent[:block.start+offset] + newRepositoriesContent + updatedSubprojectsContent[block.end+offset:]
			offset += len(newRepositoriesContent) - len(repositoriesContent)
		}
	}

	// If there are modifications, return updated content
	if len(updatedSubprojectsContent) != len(subprojectsContent) {
		updatedContent := content[:subprojectsStart] + updatedSubprojectsContent + content[subprojectsEnd:]
		return true, updatedContent
	}

	// If no changes were made, return unmodified state
	return false, content
}

// IsGradleFileWithMirrors checks if Gradle file already contains necessary mirror settings
func IsGradleFileWithMirrors(filePath string) (bool, error) {
	// Read file content
	content, err := os.ReadFile(filePath)
	if err != nil {
		return false, fmt.Errorf("failed to read file: %v", err)
	}

	contentStr := string(content)

	// Check if all required mirrors already exist
	for _, mirrorURL := range AliYunMirrorUrls {
		var regexPattern string
		if strings.HasSuffix(strings.ToLower(filePath), ".gradle.kts") {
			// Kotlin DSL format matching
			regexPattern = fmt.Sprintf(`maven\(url\s*=\s*["']%s["']\)`, regexp.QuoteMeta(mirrorURL))
		} else {
			// Groovy DSL format matching, add flexibility for spaces and quotes
			regexPattern = fmt.Sprintf(`maven\s*{\s*url\s*[=]?\s*['"]%s['"]\s*}`, regexp.QuoteMeta(mirrorURL))
		}

		regex := regexp.MustCompile(regexPattern)
		if !regex.MatchString(contentStr) {
			return false, nil
		}
	}

	return true, nil
}
