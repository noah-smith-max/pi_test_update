package utils

import "fmt"

// GradleReplaceFile stores information about Gradle files that need to be replaced
type GradleReplaceFile struct {
	OriginalPath    string // Original file path
	RecommendedPath string // Recommended file path
}

// GradleFilesToReplace global variable, stores list of Gradle files that need to be replaced
var GradleFilesToReplace []GradleReplaceFile

// HasGradleFilesToReplace checks if there are Gradle files that need to be replaced
func HasGradleFilesToReplace() bool {
	// Directly check if GradleFilesToReplace has content
	return len(GradleFilesToReplace) > 0
}

// GenerateGradleReplaceScript generates PowerShell script content for Gradle file replacement
func GenerateGradleReplaceScript(filesToReplace []GradleReplaceFile) string {
	psContent := ""

	psContent += "# Gradle Configuration Files\n"
	psContent += "Write-Host Checking Gradle configuration files...\n"
	psContent += "$recommendedFilesFound = $false\n"
	psContent += "$filesToReplace = @()\n\n"
	psContent += "# Define files to check for replacement\n"
	for _, file := range filesToReplace {
		psContent += fmt.Sprintf("$filesToReplace += @{ Original='%s'; Recommended='%s' }\n", file.OriginalPath, file.RecommendedPath)
		psContent += "$recommendedFilesFound = $true\n"
	}
	psContent += "\n"
	psContent += "if ($recommendedFilesFound) {"
	psContent += "    Write-Host ''\n"
	psContent += "    Write-Host 'Replacing files...'\n"
	psContent += "    foreach ($item in $filesToReplace) {\n"
	psContent += "        $originalFile = $item.Original\n"
	psContent += "        $recommendedFile = $item.Recommended\n"
	psContent += "        $backupFile = $originalFile + '.bak'\n"
	psContent += "        \n"
	psContent += "        # Check if recommended file exists before replacement\n"
	psContent += "        if (Test-Path $recommendedFile) {\n"
	psContent += "            Write-Host \"   Backing up: $originalFile -> $backupFile\"\n"
	psContent += "            Move-Item -Path $originalFile -Destination $backupFile -Force\n"
	psContent += "            \n"
	psContent += "            Write-Host \"   Replacing: $originalFile with $recommendedFile\"\n"
	psContent += "            Move-Item -Path $recommendedFile -Destination $originalFile -Force\n"
	psContent += "            \n"
	psContent += "            Write-Host \"   Done\"\n"
	psContent += "        } else {\n"
	psContent += "            Write-Host \"   Skipping: Recommended file $recommendedFile not found\"\n"
	psContent += "        }\n"
	psContent += "    }\n"
	psContent += "    Write-Host ''\n"
	psContent += "    Write-Host 'All files have been replaced. Original files are backed up with .bak extension.'\n"
	psContent += "    Write-Host ''\n"
	psContent += "} else {\n"
	psContent += "    Write-Host 'No files were replaced.'\n"
	psContent += "}"
	psContent += "\n"

	return psContent
}

// GenerateGradleReplaceBatchScript generates batch script content for Gradle file replacement
func GenerateGradleReplaceBatchScript(filesToReplace []GradleReplaceFile) string {
	batContent := ""

	batContent += "REM Gradle Configuration Files\n"
	batContent += "echo Checking Gradle configuration files...\n"
	batContent += "set RECOMMENDED_FILES_FOUND=0\n"
	batContent += "setlocal enabledelayedexpansion\n"
	batContent += "set FILES_TO_REPLACE=\n\n"
	batContent += "REM Define files to check for replacement\n"
	for _, file := range filesToReplace {
		batContent += fmt.Sprintf("set ORIGINAL_FILE=\"%s\"\n", file.OriginalPath)
		batContent += fmt.Sprintf("set RECOMMENDED_FILE=\"%s\"\n", file.RecommendedPath)
		batContent += "set FILES_TO_REPLACE=!FILES_TO_REPLACE! !ORIGINAL_FILE! !RECOMMENDED_FILE!\n"
		batContent += "set RECOMMENDED_FILES_FOUND=1\n"
		batContent += "echo.\n"
		batContent += "echo    Recommended Gradle configuration file available:\n"
		batContent += "echo    - Original file: !ORIGINAL_FILE!\n"
		batContent += "echo    - Recommended file: !RECOMMENDED_FILE!\n"
	}
	batContent += "\n"
	batContent += "if !RECOMMENDED_FILES_FOUND! equ 1 (\n"
	batContent += "    echo.\n"
	batContent += "    echo.\n"
	batContent += "    echo Replacing files...\n"
	batContent += "    set ORIGINAL_FILE=\n"
	batContent += "    for %%a in (!FILES_TO_REPLACE!) do (\n"
	batContent += "        if not defined ORIGINAL_FILE (\n"
	batContent += "            set ORIGINAL_FILE=%%a\n"
	batContent += "        ) else (\n"
	batContent += "            set RECOMMENDED_FILE=%%a\n"
	batContent += "            set BACKUP_FILE=!ORIGINAL_FILE!.bak\n"
	batContent += "            echo.\n"
	batContent += "            REM Check if recommended file exists before replacement\n"
	batContent += "            if exist !RECOMMENDED_FILE! (\n"
	batContent += "                echo    Backing up: !ORIGINAL_FILE! -^> !BACKUP_FILE!\n"
	batContent += "                ren \"!ORIGINAL_FILE!\" \"!BACKUP_FILE!\" ^>nul\n"
	batContent += "                echo    Replacing: !ORIGINAL_FILE! with !RECOMMENDED_FILE!\n"
	batContent += "                ren \"!RECOMMENDED_FILE!\" \"!ORIGINAL_FILE!\" ^>nul\n"
	batContent += "                echo    Done\n"
	batContent += "            ) else (\n"
	batContent += "                echo    Skipping: Recommended file !RECOMMENDED_FILE! not found\n"
	batContent += "            )\n"
	batContent += "            set ORIGINAL_FILE=\n"
	batContent += "            set RECOMMENDED_FILE=\n"
	batContent += "        )\n"
	batContent += "    )\n"
	batContent += "    echo.\n"
	batContent += "    echo All files have been replaced. Original files are backed up with .bak extension.\n"
	batContent += "    echo."
	batContent += ")\n"
	return batContent
}

// GenerateGradleReplaceShellScript generates shell script content for Gradle file replacement
func GenerateGradleReplaceShellScript(filesToReplace []GradleReplaceFile) string {
	shContent := ""

	shContent += "# Gradle Configuration Files\n"
	shContent += "echo Checking Gradle configuration files...\n"
	shContent += "RECOMMENDED_FILES_FOUND=0\n"
	shContent += "\n"
	shContent += "# Define files to check for replacement\n"
	for _, file := range filesToReplace {
		shContent += fmt.Sprintf("ORIGINAL_FILE=\"%s\"\n", file.OriginalPath)
		shContent += fmt.Sprintf("RECOMMENDED_FILE=\"%s\"\n", file.RecommendedPath)
		shContent += "RECOMMENDED_FILES_FOUND=1\n"
		shContent += "echo\n"
		shContent += "echo    Recommended Gradle configuration file available:\n"
		shContent += "echo    - Original file: $ORIGINAL_FILE\n"
		shContent += "echo    - Recommended file: $RECOMMENDED_FILE\n"
		shContent += "\n"
		shContent += "# Store files for processing\n"
		shContent += "echo \"$ORIGINAL_FILE\" >> .gradle_files_to_replace.tmp\n"
		shContent += "echo \"$RECOMMENDED_FILE\" >> .gradle_files_to_replace.tmp\n"
	}
	shContent += "\n"
	shContent += "if [ $RECOMMENDED_FILES_FOUND -eq 1 ]; then\n"
	shContent += "    echo\n"
	shContent += "    echo \"Replacing files...\"\n"
	shContent += "    \n"
	shContent += "    # Process files in pairs\n"
	shContent += "    while IFS= read -r ORIGINAL_FILE && IFS= read -r RECOMMENDED_FILE; do\n"
	shContent += "        BACKUP_FILE=\"$ORIGINAL_FILE.bak\"\n"
	shContent += "        \n"
	shContent += "        # Check if recommended file exists before replacement\n"
	shContent += "        if [ -f \"$RECOMMENDED_FILE\" ]; then\n"
	shContent += "            echo \"   Backing up: $ORIGINAL_FILE -> $BACKUP_FILE\"\n"
	shContent += "            mv -f \"$ORIGINAL_FILE\" \"$BACKUP_FILE\"\n"
	shContent += "            \n"
	shContent += "            echo \"   Replacing: $ORIGINAL_FILE with $RECOMMENDED_FILE\"\n"
	shContent += "            mv -f \"$RECOMMENDED_FILE\" \"$ORIGINAL_FILE\"\n"
	shContent += "            \n"
	shContent += "            echo \"   Done\"\n"
	shContent += "        else\n"
	shContent += "            echo \"   Skipping: Recommended file $RECOMMENDED_FILE not found\"\n"
	shContent += "        fi\n"
	shContent += "        echo\n"
	shContent += "    done < .gradle_files_to_replace.tmp\n"
	shContent += "    \n"
	shContent += "    # Clean up temporary file\n"
	shContent += "    rm -f .gradle_files_to_replace.tmp\n"
	shContent += "    \n"
	shContent += "    echo \"All files have been replaced. Original files are backed up with .bak extension.\"\n"
	shContent += "    echo\n"
	shContent += "else\n"
	shContent += "    echo \"No files were replaced.\"\n"
	shContent += "fi\n"
	return shContent
}
