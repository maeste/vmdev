package firecracker

import (
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"time"
)

// Config represents Firecracker JSON config
type Config struct {
	BootSource    BootSource    `json:"boot-source"`
	Drives       []Drive       `json:"drives"`
	NetworkInterfaces []NetworkInterface `json:"network-interfaces"`
	MachineConfig MachineConfig `json:"machine-config"`
}

type BootSource struct {
	KernelImagePath string `json:"kernel_image_path"`
	BootArgs        string `json:"boot_args"`
}

type Drive struct {
	DriveID      string `json:"drive_id"`
	PathOnHost   string `json:"path_on_host"`
	IsReadOnly   bool   `json:"is_read_only"`
	IsRootDevice bool   `json:"is_root_device"`
}

type NetworkInterface struct {
	IfaceID     string `json:"iface_id"`
	HostDevName string `json:"host_dev_name"`
	GuestMac    string `json:"guest_mac"`
}

type MachineConfig struct {
	VcpuCount  int `json:"vcpu_count"`
	MemSizeMib int `json:"mem_size_mib"`
}

// StartWithConfig starts Firecracker with a JSON config file
func StartWithConfig(firecrackerPath, socketPath, configPath string) (*exec.Cmd, error) {
	// Remove existing socket if present
	os.Remove(socketPath)

	cmd := exec.Command(firecrackerPath, "--api-sock", socketPath, "--config-file", configPath)
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr

	if err := cmd.Start(); err != nil {
		return nil, fmt.Errorf("failed to start firecracker: %w", err)
	}

	// Wait a moment for the VM to start
	time.Sleep(2 * time.Second)

	return cmd, nil
}

// CreateConfigFile creates a Firecracker config JSON file
func CreateConfigFile(kernelPath, rootfsPath, vmIP, tapDevice string, vcpus, memory int) (string, error) {
	cfg := Config{
		BootSource: BootSource{
			KernelImagePath: kernelPath,
			BootArgs:        fmt.Sprintf("console=ttyS0 reboot=k panic=1 ip=%s::10.0.0.1:255.255.255.0::eth0:off", vmIP),
		},
		Drives: []Drive{
			{
				DriveID:      "rootfs",
				PathOnHost:   rootfsPath,
				IsReadOnly:   true,
				IsRootDevice: true,
			},
		},
		NetworkInterfaces: []NetworkInterface{
			{
				IfaceID:     "eth0",
				HostDevName: tapDevice,
				GuestMac:    "06:00:00:00:00:01",
			},
		},
		MachineConfig: MachineConfig{
			VcpuCount:  vcpus,
			MemSizeMib: memory,
		},
	}

	data, err := json.MarshalIndent(cfg, "", "  ")
	if err != nil {
		return "", err
	}

	// Write to temp file
	tmpPath := filepath.Join(os.TempDir(), "fc-config.json")
	if err := os.WriteFile(tmpPath, data, 0644); err != nil {
		return "", err
	}

	return tmpPath, nil
}
