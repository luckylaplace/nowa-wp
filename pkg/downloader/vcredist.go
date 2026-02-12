// Package downloader provides VC++ Redistributable checking for Windows.
package downloader

import (
	"fmt"
	"os/exec"
	"syscall"

	"golang.org/x/sys/windows/registry"
)

// VCRedistInfo contains information about VC++ Redistributable.
type VCRedistInfo struct {
	Installed bool
	Version   string
}

// CheckVCRedist checks if VC++ Redistributable is installed.
func CheckVCRedist() (*VCRedistInfo, error) {
	// Check for Visual C++ 2015-2022 x64 Redistributable
	key, err := registry.OpenKey(
		registry.LOCAL_MACHINE,
		`SOFTWARE\Microsoft\VisualStudio\14.0\VC\Runtimes\x64`,
		registry.QUERY_VALUE,
	)
	if err != nil {
		// Try alternate path
		key, err = registry.OpenKey(
			registry.LOCAL_MACHINE,
			`SOFTWARE\Wow6432Node\Microsoft\VisualStudio\14.0\VC\Runtimes\x64`,
			registry.QUERY_VALUE,
		)
		if err != nil {
			return &VCRedistInfo{Installed: false}, nil
		}
	}
	defer key.Close()

	installed, _, err := key.GetIntegerValue("Installed")
	if err != nil {
		return &VCRedistInfo{Installed: false}, nil
	}

	version, _, _ := key.GetStringValue("Version")

	return &VCRedistInfo{
		Installed: installed == 1,
		Version:   version,
	}, nil
}

// VCRedistDownloadURL is the URL for VC++ Redistributable download.
const VCRedistDownloadURL = "https://aka.ms/vs/17/release/vc_redist.x64.exe"

// InstallVCRedist downloads and installs VC++ Redistributable silently.
func InstallVCRedist(installerPath string) error {
	// Run installer with silent flags
	cmd := exec.Command(installerPath, "/install", "/quiet", "/norestart")
	cmd.SysProcAttr = &syscall.SysProcAttr{HideWindow: true}

	if err := cmd.Run(); err != nil {
		return fmt.Errorf("failed to install VC++ Redistributable: %w", err)
	}

	return nil
}
