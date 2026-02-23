#!/bin/bash

# Clean up build directory
rm -rf "bin" 2>/dev/null

# Create build directory
mkdir -p bin 2>/dev/null
mkdir -p cmd/start/resources 2>/dev/null

# Check if MIXPANEL_TOKEN environment variable is set
if [ -z "$MIXPANEL_TOKEN" ]; then
    echo "Error: MIXPANEL_TOKEN environment variable is not set"
    exit 1
fi

# Check if jq is installed
if ! command -v jq &> /dev/null; then
    echo "Error: jq is not installed. Please install jq to parse version.json"
    exit 1
fi

# Parse version information from version.json using jq
echo "Parsing version information..."
MAIN_VERSION=$(jq -r '.main.version_name' version.json)
if [ $? -ne 0 ] || [ -z "$MAIN_VERSION" ]; then
    echo "Error: Failed to parse main.version_name from version.json"
    exit 1
fi

MAIN_VERSION_CODE=$(jq -r '.main.version_code' version.json)
if [ $? -ne 0 ] || [ -z "$MAIN_VERSION_CODE" ]; then
    echo "Error: Failed to parse main.version_code from version.json"
    exit 1
fi

UPDATE_VERSION=$(jq -r '.update_info.version_name' version.json)
if [ $? -ne 0 ] || [ -z "$UPDATE_VERSION" ]; then
    echo "Error: Failed to parse update_info.version_name from version.json"
    exit 1
fi

UPDATE_VERSION_CODE=$(jq -r '.update_info.version_code' version.json)
if [ $? -ne 0 ] || [ -z "$UPDATE_VERSION_CODE" ]; then
    echo "Error: Failed to parse update_info.version_code from version.json"
    exit 1
fi

FLUTTER_VERSION=$(jq -r '.flutter_info.version_name' version.json)
if [ $? -ne 0 ] || [ -z "$FLUTTER_VERSION" ]; then
    echo "Error: Failed to parse flutter_info.version_name from version.json"
    exit 1
fi

FLUTTER_VERSION_CODE=$(jq -r '.flutter_info.version_code' version.json)
if [ $? -ne 0 ] || [ -z "$FLUTTER_VERSION_CODE" ]; then
    echo "Error: Failed to parse flutter_info.version_code from version.json"
    exit 1
fi

ANDROID_VERSION=$(jq -r '.android_info.version_name' version.json)
if [ $? -ne 0 ] || [ -z "$ANDROID_VERSION" ]; then
    echo "Error: Failed to parse android_info.version_name from version.json"
    exit 1
fi

ANDROID_VERSION_CODE=$(jq -r '.android_info.version_code' version.json)
if [ $? -ne 0 ] || [ -z "$ANDROID_VERSION_CODE" ]; then
    echo "Error: Failed to parse android_info.version_code from version.json"
    exit 1
fi

JAVA_VERSION=$(jq -r '.java_info.version_name' version.json)
if [ $? -ne 0 ] || [ -z "$JAVA_VERSION" ]; then
    echo "Error: Failed to parse java_info.version_name from version.json"
    exit 1
fi

JAVA_VERSION_CODE=$(jq -r '.java_info.version_code' version.json)
if [ $? -ne 0 ] || [ -z "$JAVA_VERSION_CODE" ]; then
    echo "Error: Failed to parse java_info.version_code from version.json"
    exit 1
fi

# Compile main (first, so it can be embedded in start)
echo "Compiling main..."
go build -ldflags "-X main.Version=${MAIN_VERSION} -X main.VersionCode=${MAIN_VERSION_CODE} -X pi/internal/utils.MixpanelToken=${MIXPANEL_TOKEN}" -o bin/pi_main cmd/main/main.go
if [ $? -ne 0 ]; then
    echo "Failed to compile main"
    exit 1
fi

# Compile update (second, so it can be embedded in start)
echo "Compiling update..."
go build -ldflags "-X main.Version=${UPDATE_VERSION} -X main.VersionCode=${UPDATE_VERSION_CODE} -X pi/internal/utils.MixpanelToken=${MIXPANEL_TOKEN}" -o bin/pi_update cmd/update/main.go
if [ $? -ne 0 ]; then
    echo "Failed to compile update"
    exit 1
fi

# Create a simplified version.json with only main and update information
echo "Creating simplified version.json for start..."
jq '{main: .main, update_info: .update_info}' version.json > cmd/start/resources/version.json
if [ $? -ne 0 ]; then
    echo "Error: Failed to create simplified version.json"
    exit 1
fi

# Copy main and update to start/resources directory
echo "Copying files to start/resources directory..."
cp bin/pi_main cmd/start/resources/pi_main 2>/dev/null
cp bin/pi_update cmd/start/resources/pi_update 2>/dev/null

# Compile android_process
echo "Compiling android_process..."
go build -ldflags "-X main.Version=${ANDROID_VERSION} -X main.VersionCode=${ANDROID_VERSION_CODE} -X pi/internal/utils.MixpanelToken=${MIXPANEL_TOKEN}" -o bin/android_process cmd/android_process/main.go
if [ $? -ne 0 ]; then
    echo "Failed to compile android_process"
    exit 1
fi

# Compile flutter_process
echo "Compiling flutter_process..."
go build -ldflags "-X main.Version=${FLUTTER_VERSION} -X main.VersionCode=${FLUTTER_VERSION_CODE} -X pi/internal/utils.MixpanelToken=${MIXPANEL_TOKEN}" -o bin/flutter_process cmd/flutter_process/main.go
if [ $? -ne 0 ]; then
    echo "Failed to compile flutter_process"
    exit 1
fi

# Compile java_process
echo "Compiling java_process..."
go build -ldflags "-X main.Version=${JAVA_VERSION} -X main.VersionCode=${JAVA_VERSION_CODE} -X pi/internal/utils.MixpanelToken=${MIXPANEL_TOKEN}" -o bin/java_process cmd/java_process/main.go
if [ $? -ne 0 ]; then
    echo "Failed to compile java_process"
    exit 1
fi

# Compile start (last, so it can embed main, update and version.json)
echo "Compiling start..."
go build -ldflags "-X pi/internal/utils.MixpanelToken=${MIXPANEL_TOKEN}" -o bin/pi cmd/start/main.go
if [ $? -ne 0 ]; then
    echo "Failed to compile start"
    exit 1
fi

# Create windows versions
if [ "$1" = "--windows" ]; then
    echo "Compiling for Windows..."
    mkdir -p bin/windows 2>/dev/null
    mkdir -p cmd/start/resources/windows 2>/dev/null
    
    # Compile main for Windows
    GOOS=windows GOARCH=amd64 go build -ldflags "-X main.Version=${MAIN_VERSION} -X main.VersionCode=${MAIN_VERSION_CODE} -X pi/internal/utils.MixpanelToken=${MIXPANEL_TOKEN}" -o bin/windows/pi_main.exe cmd/main/main.go
    if [ $? -ne 0 ]; then
        echo "Failed to compile main for Windows"
        exit 1
    fi
    
    # Compile update for Windows
    GOOS=windows GOARCH=amd64 go build -ldflags "-X main.Version=${UPDATE_VERSION} -X main.VersionCode=${UPDATE_VERSION_CODE} -X pi/internal/utils.MixpanelToken=${MIXPANEL_TOKEN}" -o bin/windows/pi_update.exe cmd/update/main.go
    if [ $? -ne 0 ]; then
        echo "Failed to compile update for Windows"
        exit 1
    fi
    
    # Copy files for Windows
    cp bin/windows/pi_main.exe cmd/start/resources/pi_main.exe 2>/dev/null
    cp bin/windows/pi_update.exe cmd/start/resources/pi_update.exe 2>/dev/null
    
    # Create a simplified version.json for Windows
    jq '{main: .main, update_info: .update_info}' version.json > cmd/start/resources/version.json
    if [ $? -ne 0 ]; then
        echo "Error: Failed to create simplified version.json for Windows"
        exit 1
    fi
    
    # Compile start for Windows
    GOOS=windows GOARCH=amd64 go build -ldflags "-X pi/internal/utils.MixpanelToken=${MIXPANEL_TOKEN}" -o bin/windows/pi.exe cmd/start/main.go
    if [ $? -ne 0 ]; then
        echo "Failed to compile start for Windows"
        exit 1
    fi
    
    # Compile other modules for Windows
    GOOS=windows GOARCH=amd64 go build -ldflags "-X main.Version=${ANDROID_VERSION} -X main.VersionCode=${ANDROID_VERSION_CODE} -X pi/internal/utils.MixpanelToken=${MIXPANEL_TOKEN}" -o bin/windows/android_process.exe cmd/android_process/main.go
    GOOS=windows GOARCH=amd64 go build -ldflags "-X main.Version=${FLUTTER_VERSION} -X main.VersionCode=${FLUTTER_VERSION_CODE} -X pi/internal/utils.MixpanelToken=${MIXPANEL_TOKEN}" -o bin/windows/flutter_process.exe cmd/flutter_process/main.go
    GOOS=windows GOARCH=amd64 go build -ldflags "-X main.Version=${JAVA_VERSION} -X main.VersionCode=${JAVA_VERSION_CODE} -X pi/internal/utils.MixpanelToken=${MIXPANEL_TOKEN}" -o bin/windows/java_process.exe cmd/java_process/main.go
fi

echo "All files compiled successfully!"
echo "Generated files: " 
echo "- bin/android_process (Version: ${ANDROID_VERSION}, Code: ${ANDROID_VERSION_CODE})" 
echo "- bin/flutter_process (Version: ${FLUTTER_VERSION}, Code: ${FLUTTER_VERSION_CODE})" 
echo "- bin/java_process (Version: ${JAVA_VERSION}, Code: ${JAVA_VERSION_CODE})" 
echo "- bin/pi (with embedded pi_main, pi_update and version.json)" 
echo "- bin/pi_update (Version: ${UPDATE_VERSION}, Code: ${UPDATE_VERSION_CODE})" 
echo "- bin/pi_main (Version: ${MAIN_VERSION}, Code: ${MAIN_VERSION_CODE})"

if [ "$1" = "--windows" ]; then
    echo "Windows files: "
    echo "- bin/windows/android_process.exe"
    echo "- bin/windows/flutter_process.exe"
    echo "- bin/windows/java_process.exe"
    echo "- bin/windows/pi.exe"
    echo "- bin/windows/pi_update.exe"
    echo "- bin/windows/pi_main.exe"
fi