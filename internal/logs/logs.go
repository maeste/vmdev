package logs

import (
	"bufio"
	"bytes"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"
	"time"

	"github.com/fatih/color"
	"github.com/user/vmdev/internal/errors"
	"github.com/user/vmdev/internal/output"
)

// LogReader handles reading and displaying VM logs
type LogReader struct {
	vmName string
	vmDir  string
}

// New creates a new LogReader for the specified VM
func New(vmName, vmDir string) *LogReader {
	return &LogReader{
		vmName: vmName,
		vmDir:  vmDir,
	}
}

// BootLogPath returns the path to the boot log file
func (r *LogReader) BootLogPath() string {
	return filepath.Join(r.vmDir, "logs", "boot.log")
}

// SystemLogPath returns the path to the system log file
func (r *LogReader) SystemLogPath() string {
	return filepath.Join(r.vmDir, "logs", "system.log")
}

// LogsDir returns the logs directory path
func (r *LogReader) LogsDir() string {
	return filepath.Join(r.vmDir, "logs")
}

// ReadBootLog reads and returns boot log content
func (r *LogReader) ReadBootLog() (string, error) {
	logPath := r.BootLogPath()
	return r.readLogFile(logPath)
}

// ReadSystemLog reads and returns system log content
func (r *LogReader) ReadSystemLog() (string, error) {
	logPath := r.SystemLogPath()
	return r.readLogFile(logPath)
}

// readLogFile reads a log file and returns its content
func (r *LogReader) readLogFile(path string) (string, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		if os.IsNotExist(err) {
			return "", nil
		}
		return "", errors.OperationFailed("reading log file", err)
	}
	return string(data), nil
}

// GetLastNLines returns the last n lines of a string
func GetLastNLines(content string, n int) string {
	if n <= 0 {
		return content
	}

	scanner := bufio.NewScanner(strings.NewReader(content))
	var lines []string
	for scanner.Scan() {
		lines = append(lines, scanner.Text())
	}

	if len(lines) <= n {
		return content
	}

	return strings.Join(lines[len(lines)-n:], "\n")
}

// ColorizeLogOutput adds color to log lines based on content
func ColorizeLogOutput(content string) string {
	var colored bytes.Buffer
	scanner := bufio.NewScanner(strings.NewReader(content))

	errorPattern := regexp.MustCompile(`(?i)(error|fail|failed|fatal|panic|critical)`)
	warningPattern := regexp.MustCompile(`(?i)(warn|warning)`)

	for scanner.Scan() {
		line := scanner.Text()

		if errorPattern.MatchString(line) {
			colored.WriteString(color.RedString(line))
		} else if warningPattern.MatchString(line) {
			colored.WriteString(color.YellowString(line))
		} else {
			colored.WriteString(line)
		}
		colored.WriteString("\n")
	}

	return colored.String()
}

// ColorizeLogOutputWithPrefix adds color to log lines with a prefix indicator
func ColorizeLogOutputWithPrefix(content string, prefix string) string {
	var colored bytes.Buffer
	scanner := bufio.NewScanner(strings.NewReader(content))

	errorPattern := regexp.MustCompile(`(?i)(error|fail|failed|fatal|panic|critical)`)
	warningPattern := regexp.MustCompile(`(?i)(warn|warning)`)

	for scanner.Scan() {
		line := scanner.Text()

		if errorPattern.MatchString(line) {
			colored.WriteString(color.RedString(prefix + line))
		} else if warningPattern.MatchString(line) {
			colored.WriteString(color.YellowString(prefix + line))
		} else {
			colored.WriteString(prefix + line)
		}
		colored.WriteString("\n")
	}

	return colored.String()
}

// DisplayBootLog displays boot logs with optional line limiting
func (r *LogReader) DisplayBootLog(lines int) error {
	content, err := r.ReadBootLog()
	if err != nil {
		return err
	}

	if content == "" {
		output.Infoln("No boot logs found")
		return nil
	}

	if lines > 0 {
		content = GetLastNLines(content, lines)
	}

	fmt.Print(ColorizeLogOutput(content))
	return nil
}

// DisplaySystemLog displays system logs with optional line limiting
func (r *LogReader) DisplaySystemLog(lines int) error {
	content, err := r.ReadSystemLog()
	if err != nil {
		return err
	}

	if content == "" {
		output.Infoln("No system logs found")
		return nil
	}

	if lines > 0 {
		content = GetLastNLines(content, lines)
	}

	fmt.Print(ColorizeLogOutput(content))
	return nil
}

// DisplayAllLogs displays both boot and system logs
func (r *LogReader) DisplayAllLogs(lines int) error {
	// Display boot logs
	fmt.Println("=== Boot Logs ===")
	if err := r.DisplayBootLog(lines); err != nil {
		return err
	}

	fmt.Println("\n=== System Logs ===")
	if err := r.DisplaySystemLog(lines); err != nil {
		return err
	}

	return nil
}

// FollowBootLog follows boot log output in real-time
func (r *LogReader) FollowBootLog(lines int, stopChan chan struct{}) error {
	logPath := r.BootLogPath()

	// Check if file exists
	if _, err := os.Stat(logPath); os.IsNotExist(err) {
		// Create the logs directory if it doesn't exist
		if err := os.MkdirAll(filepath.Dir(logPath), 0755); err != nil {
			return errors.OperationFailed("creating logs directory", err)
		}
		// Create empty file
		if _, err := os.Create(logPath); err != nil {
			return errors.OperationFailed("creating log file", err)
		}
	}

	file, err := os.Open(logPath)
	if err != nil {
		return errors.OperationFailed("opening log file", err)
	}
	defer file.Close()

	// Seek to end of file
	_, err = file.Seek(0, 2)
	if err != nil {
		return errors.OperationFailed("seeking in log file", err)
	}

	reader := bufio.NewReader(file)
	lastLines := lines

	// If lines > 0, we need to track lines
	if lastLines > 0 {
		// Read existing content to get last N lines
		content, err := os.ReadFile(logPath)
		if err == nil && len(content) > 0 {
			existingLines := GetLastNLines(string(content), lastLines)
			fmt.Print(ColorizeLogOutput(existingLines))
		}
	}

	for {
		select {
		case <-stopChan:
			return nil
		default:
			line, err := reader.ReadString('\n')
			if err != nil {
				// Small sleep to avoid busy loop
				time.Sleep(100 * time.Millisecond)
				continue
			}
			if line != "" {
				colored := ColorizeLogOutput(line)
				fmt.Print(colored)
			}
		}
	}
}

// GetJournalLogs retrieves system journal logs for the VM
// This requires the VM to be running and accessible via SSH
func (r *LogReader) GetJournalLogs(lines int) (string, error) {
	// Try to get journal logs via SSH if VM is running
	// This is a placeholder - actual implementation would SSH into the VM
	// For now, return empty string as journal logs require running VM
	return "", nil
}

// GetJournalLogsRemote gets journal logs from a running VM via SSH
func (r *LogReader) GetJournalLogsRemote(sshPort int, lines int) (string, error) {
	if sshPort <= 0 {
		return "", nil
	}

	// Build journalctl command
	args := []string{
		"-p", "info",
		"-n", fmt.Sprintf("%d", lines),
		"-t", "qemu",
	}

	// Try to execute via SSH
	cmdArgs := []string{
		"-o", "StrictHostKeyChecking=no",
		"-o", "ConnectTimeout=5",
		"-p", fmt.Sprintf("%d", sshPort),
		"root@localhost",
		"journalctl",
	}
	cmdArgs = append(cmdArgs, args...)
	cmd := exec.Command("ssh", cmdArgs...)

	output, err := cmd.Output()
	if err != nil {
		// Journal logs may not be available
		return "", nil
	}

	return string(output), nil
}
