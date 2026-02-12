//go:build windows

package platform

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"syscall"
	"unsafe"

	"golang.org/x/sys/windows"
)

func init() {
	Manager = &WindowsManager{}
}

// WindowsManager implements OSManager for Windows.
type WindowsManager struct{}

func (w *WindowsManager) GetHostsPath() string {
	systemRoot := os.Getenv("SystemRoot")
	if systemRoot == "" {
		systemRoot = `C:\Windows`
	}
	return filepath.Join(systemRoot, "System32", "drivers", "etc", "hosts")
}

func (w *WindowsManager) GetDefaultDataPath() string {
	localAppData := os.Getenv("LOCALAPPDATA")
	if localAppData == "" {
		home, _ := os.UserHomeDir()
		localAppData = filepath.Join(home, "AppData", "Local")
	}
	return filepath.Join(localAppData, "NovaWP")
}

func (w *WindowsManager) IsAdmin() bool {
	var sid *windows.SID

	// Well-known SID for Administrators group
	err := windows.AllocateAndInitializeSid(
		&windows.SECURITY_NT_AUTHORITY,
		2,
		windows.SECURITY_BUILTIN_DOMAIN_RID,
		windows.DOMAIN_ALIAS_RID_ADMINS,
		0, 0, 0, 0, 0, 0,
		&sid,
	)
	if err != nil {
		return false
	}
	defer windows.FreeSid(sid)

	token := windows.Token(0)
	member, err := token.IsMember(sid)
	if err != nil {
		return false
	}

	return member
}

func (w *WindowsManager) SetFirewallRule(name string, port int, exe string) error {
	// netsh advfirewall firewall add rule name="NovaWP - Nginx" dir=in action=allow protocol=TCP localport=8080
	args := []string{
		"advfirewall", "firewall", "add", "rule",
		fmt.Sprintf("name=NovaWP - %s", name),
		"dir=in",
		"action=allow",
		"protocol=TCP",
		fmt.Sprintf("localport=%d", port),
	}

	if exe != "" {
		args = append(args, fmt.Sprintf("program=%s", exe))
	}

	cmd := exec.Command("netsh", args...)
	cmd.SysProcAttr = &syscall.SysProcAttr{HideWindow: true}
	return cmd.Run()
}

func (w *WindowsManager) RemoveFirewallRule(name string) error {
	cmd := exec.Command("netsh", "advfirewall", "firewall", "delete", "rule",
		fmt.Sprintf("name=NovaWP - %s", name))
	cmd.SysProcAttr = &syscall.SysProcAttr{HideWindow: true}
	return cmd.Run()
}

func (w *WindowsManager) GetPHPSocketType() string {
	// Windows doesn't support Unix sockets well, use TCP
	return "tcp"
}

func (w *WindowsManager) HideProcessWindow() bool {
	return true
}

// CreateJobObject creates a Windows Job Object for child process management.
// When the parent process terminates, all child processes in the job are also terminated.
// This prevents zombie processes when NovaWP crashes.
func CreateJobObject() (windows.Handle, error) {
	job, err := windows.CreateJobObject(nil, nil)
	if err != nil {
		return 0, fmt.Errorf("failed to create job object: %w", err)
	}

	// Set the job to terminate all processes when the job handle is closed
	info := windows.JOBOBJECT_EXTENDED_LIMIT_INFORMATION{
		BasicLimitInformation: windows.JOBOBJECT_BASIC_LIMIT_INFORMATION{
			LimitFlags: windows.JOB_OBJECT_LIMIT_KILL_ON_JOB_CLOSE,
		},
	}

	_, err = windows.SetInformationJobObject(
		job,
		windows.JobObjectExtendedLimitInformation,
		uintptr(unsafe.Pointer(&info)),
		uint32(unsafe.Sizeof(info)),
	)
	if err != nil {
		windows.CloseHandle(job)
		return 0, fmt.Errorf("failed to set job object info: %w", err)
	}

	return job, nil
}

// AssignProcessToJob assigns a process to the given job object.
func AssignProcessToJob(job windows.Handle, process windows.Handle) error {
	return windows.AssignProcessToJobObject(job, process)
}

func (w *WindowsManager) KillProcessByName(name string) error {
	cmd := exec.Command("taskkill", "/F", "/IM", name)
	cmd.SysProcAttr = &syscall.SysProcAttr{HideWindow: true}
	return cmd.Run()
}
