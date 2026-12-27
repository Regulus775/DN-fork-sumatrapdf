package main

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"sort"
	"strings"
)

var (
	// Fallback SDK versions if directory scanning fails
	sdkVersions = []string{
		"10.0.26100.0",
		"10.0.22621.0",
		"10.0.22000.0",
		"10.0.20348.0",
		"10.0.19041.0",
		"10.0.18362.0",
		"10.0.17134.0",
		"10.0.16299.0",
		"10.0.15063.0",
	}

	msBuildName = `MSBuild\Current\Bin\MSBuild.exe`

	vsBasePaths = []string{
		// VS 2026 (18)
		`C:\Program Files\Microsoft Visual Studio\18\Enterprise`,
		`C:\Program Files\Microsoft Visual Studio\18\Preview`,
		`C:\Program Files\Microsoft Visual Studio\18\Community`,
		`C:\Program Files\Microsoft Visual Studio\18\Professional`,
		`C:\Program Files\Microsoft Visual Studio\18\BuildTools`,
		// VS 2022
		`C:\Program Files\Microsoft Visual Studio\2022\Enterprise`,
		`C:\Program Files\Microsoft Visual Studio\2022\Preview`,
		`C:\Program Files\Microsoft Visual Studio\2022\Community`,
		`C:\Program Files\Microsoft Visual Studio\2022\Professional`,
		`C:\Program Files\Microsoft Visual Studio\2022\BuildTools`,
	}
)

func detectPath(paths []string, name string) string {
	for _, path := range paths {
		p := filepath.Join(path, name)
		if fileExists(p) {
			return p
		}
	}
	return ""
}

func detectPathInSDK(name string) string {
	kitsBinDir := `C:\Program Files (x86)\Windows Kits\10\bin`
	if entries, err := os.ReadDir(kitsBinDir); err == nil {
		var versions []string
		for _, e := range entries {
			if e.IsDir() && strings.HasPrefix(e.Name(), "10.") {
				versions = append(versions, e.Name())
			}
		}
		sort.Sort(sort.Reverse(sort.StringSlice(versions)))
		for _, sdkVer := range versions {
			path := filepath.Join(kitsBinDir, sdkVer, name)
			if fileExists(path) {
				return path
			}
		}
	}
	for _, sdkVer := range sdkVersions {
		path := filepath.Join(kitsBinDir, sdkVer, name)
		if fileExists(path) {
			return path
		}
	}
	panic(fmt.Sprintf("Didn't find %s", name))
}

func detectMsbuildViaVswhere() string {
	vswhere := `C:\Program Files (x86)\Microsoft Visual Studio\Installer\vswhere.exe`
	if !fileExists(vswhere) {
		return ""
	}
	cmd := exec.Command(vswhere, "-latest", "-products", "*", "-requires", "Microsoft.Component.MSBuild", "-find", `MSBuild\**\Bin\MSBuild.exe`)
	out, err := cmd.Output()
	if err != nil {
		return ""
	}
	for _, line := range strings.Split(strings.TrimSpace(string(out)), "\n") {
		p := strings.TrimSpace(line)
		if p != "" && fileExists(p) {
			return p
		}
	}
	return ""
}

var didPrintMsbuildPath bool

func detectMsbuildPathMust() string {
	path := detectMsbuildViaVswhere()
	if path == "" {
		path = detectPath(vsBasePaths, msBuildName)
	}
	if path == "" {
		if p, err := exec.LookPath("msbuild.exe"); err == nil {
			path = p
		}
	}
	panicIf(path == "", fmt.Sprintf("Didn't find %s", msBuildName))
	if !didPrintMsbuildPath {
		logf("msbuild.exe: %s\n", path)
		didPrintMsbuildPath = true
	}
	return path
}

func detectSigntoolPath() string {
	return detectPathInSDK(`x64\signtool.exe`)
}

func detectMakeAppxPath() string {
	return detectPathInSDK(`x64\makeappx.exe`)
}
