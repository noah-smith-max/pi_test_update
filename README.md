# Pi Project

PI: A tool for downloading and configuring Mobile SDKs for projects, supporting Windows and macOS.(Android, Flutter + android available now; IOS, FLutter + IOS to be released soon).

## Features
### Environment Detection
- project detection
- proxy detection
   Use proxy for chinese network if proxy detected
### Dependency Detection
Detect version information for:
- Flutter
- Android ecosystem (Gradle, Build Tools, SDK, NDK, cmake)
- JAVA
### Check & Download
- check if dependencies are installed
- download missing dependencies
### Environment Config
- configure environment variables for the project to be used by code editors.
- configure the necessary global environment variables, and do not configure SDKs that are sensitive to versioning.
- for SDKs with strict version sensitivity (e.g., Flutter), shortcut commands will be configured in the project root directory to facilitate user usage.
### Build
- build the project from source code.

## Download 
- download pre-built binaries `pi` or `pi.exe` from [Releases](https://github.com/noah-smith-max/pi_project/releases);
- (macOS: add execute permission with `chmod +x pi`, Right-click and choose Open to allow it once);

## Usage
- run `pi --help` to show help.
- run `pi detect /path/to/your/project` to detect project dependencies.
- run `pi /path/to/your/project` to download sdk and configure project.
- run `pi build /path/to/your/project` to build the project from source code.
<img width="1550" height="1262" alt="Image" src="https://github.com/user-attachments/assets/1f39cd73-5f2a-484f-9351-05d5c43459c9" />

## License
This project is licensed under the Apache License 2.0 License - see the [LICENSE](LICENSE) file for details