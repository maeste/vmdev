package cmd

import (
	"fmt"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/spf13/cobra"
	"github.com/user/vmdev/internal/config"
	"github.com/user/vmdev/internal/doctor"
	"github.com/user/vmdev/internal/errors"
	"github.com/user/vmdev/internal/logs"
	"github.com/user/vmdev/internal/output"
	"github.com/user/vmdev/internal/vm"
)

var doctorCmd = &cobra.Command{
	Use:   "doctor",
	Short: "Check system requirements",
	Long: `Run diagnostics to verify system requirements are met.

Checks:
  - Nix installation and version (>=2.10)
  - KVM availability (/dev/kvm)
  - Required tools (git, ssh, zellij)
  - Templates directory
  - Config file validity
  - Available disk space (>10GB)`,
	RunE: func(cmd *cobra.Command, args []string) error {
		return runDoctor()
	},
}

func runDoctor() error {
	output.Infoln("Running system diagnostics...")
	output.Infoln("")

	checker := doctor.NewChecker()
	results := checker.RunAll()

	allPassed := true
	for _, result := range results {
		if result.Passed {
			fmt.Printf("  %s %s: %s\n", output.Success("✓"), result.Name, result.Message)
		} else {
			fmt.Printf("  %s %s: %s\n", output.Error("✗"), result.Name, result.Message)
			if result.Suggestion != "" {
				output.Infoln("    Suggestion: " + result.Suggestion)
			}
			allPassed = false
		}
	}

	output.Infoln("")

	passed := doctor.CountPassed(results)
	total := len(results)

	if allPassed {
		output.Successf("All %d checks passed!\n", total)
		return nil
	}

	output.Warningf("%d/%d checks passed\n", passed, total)
	output.Errorln("Please fix the failed checks above.")

	// Return a VMError with appropriate error code
	return errors.NewDiagnosticFailed(doctor.CountFailed(results))
}

var logsFlags struct {
	follow bool
	lines  int
}

var logsCmd = &cobra.Command{
	Use:   "logs <name> [-f] [--lines N]",
	Short: "View logs from a microVM",
	Long: `Display logs from a microVM.

Shows console output and system logs from the VM. Use --follow
to continuously stream new log entries.

Examples:
  # View recent logs (last 100 lines)
  vmdev logs myvm --lines 100

  # View all logs
  vmdev logs myvm

  # Follow log output in real-time
  vmdev logs myvm -f

  # Follow with last 50 lines
  vmdev logs myvm -f --lines 50`,
	Args: cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		name := args[0]
		return runLogs(name, logsFlags.follow, logsFlags.lines)
	},
}

func init() {
	logsCmd.Flags().BoolVarP(&logsFlags.follow, "follow", "f", false, "Follow log output in real-time")
	logsCmd.Flags().IntVar(&logsFlags.lines, "lines", 0, "Number of lines to show from the end of the log (0 = all)")
}

func runLogs(name string, follow bool, lines int) error {
	// Validate VM name
	if err := errors.ValidateVMName(name); err != nil {
		return err
	}

	// Load config
	cfg, err := config.Load()
	if err != nil {
		return errors.ConfigInvalid(err)
	}

	// Get VM to verify it exists and get directory
	v, err := vm.Get(cfg, name)
	if err != nil {
		return errors.VMNotFound(name)
	}

	vmDir := v.Dir

	// Create log reader
	logReader := logs.New(name, vmDir)

	// Check if logs directory exists
	logsDir := logReader.LogsDir()
	if _, err := os.Stat(logsDir); os.IsNotExist(err) {
		// Create logs directory if it doesn't exist
		if err := os.MkdirAll(logsDir, 0755); err != nil {
			return errors.OperationFailed("creating logs directory", err)
		}
	}

	// Handle follow mode
	if follow {
		return runLogsFollow(logReader, lines)
	}

	// Display logs
	return runLogsDisplay(logReader, lines)
}

func runLogsDisplay(logReader *logs.LogReader, lines int) error {
	// Check for boot logs
	bootLogPath := logReader.BootLogPath()
	systemLogPath := logReader.SystemLogPath()

	bootExists := false
	if _, err := os.Stat(bootLogPath); err == nil {
		bootExists = true
	}

	systemExists := false
	if _, err := os.Stat(systemLogPath); err == nil {
		systemExists = true
	}

	// If no logs exist, show informative message
	if !bootExists && !systemExists {
		output.Infoln("No logs found for this VM.")
		output.Infoln("Logs will be created when the VM starts and runs.")
		return nil
	}

	// Display boot logs
	if bootExists {
		fmt.Println("=== Boot Logs ===")
		if err := logReader.DisplayBootLog(lines); err != nil {
			return errors.OperationFailed("reading boot logs", err)
		}
	}

	// Display system logs
	if systemExists {
		if bootExists {
			fmt.Println("")
		}
		fmt.Println("=== System Logs ===")
		if err := logReader.DisplaySystemLog(lines); err != nil {
			return errors.OperationFailed("reading system logs", err)
		}
	}

	return nil
}

func runLogsFollow(logReader *logs.LogReader, lines int) error {
	// Create stop channel for graceful shutdown
	stopChan := make(chan struct{})
	sigChan := make(chan os.Signal, 1)
	signal.Notify(sigChan, syscall.SIGINT, syscall.SIGTERM)

	// Handle Ctrl+C
	go func() {
		<-sigChan
		close(stopChan)
	}()

	// Get log file paths
	bootLogPath := logReader.BootLogPath()
	systemLogPath := logReader.SystemLogPath()

	// Ensure log files exist
	for _, path := range []string{bootLogPath, systemLogPath} {
		if _, err := os.Stat(path); os.IsNotExist(err) {
			// Create empty log file
			if _, err := os.Create(path); err != nil {
				return errors.OperationFailed("creating log file", err)
			}
		}
	}

	// Show initial logs
	fmt.Println("=== Following logs (Ctrl+C to exit) ===")
	fmt.Println("")

	// Use boot log for following (most common case)
	// We follow the boot log and check for system log updates
	if err := followLogFile(bootLogPath, lines, stopChan); err != nil {
		return err
	}

	return nil
}

func followLogFile(path string, initialLines int, stopChan chan struct{}) error {
	file, err := os.Open(path)
	if err != nil {
		return errors.OperationFailed("opening log file", err)
	}
	defer file.Close()

	// Seek to end of file
	_, err = file.Seek(0, 2)
	if err != nil {
		return errors.OperationFailed("seeking in log file", err)
	}

	// If initialLines > 0, show last N lines first
	if initialLines > 0 {
		content, err := os.ReadFile(path)
		if err == nil && len(content) > 0 {
			existingLines := logs.GetLastNLines(string(content), initialLines)
			colored := logs.ColorizeLogOutput(existingLines)
			fmt.Print(colored)
		}
	}

	reader := make([]byte, 1)
	buffer := ""

	for {
		select {
		case <-stopChan:
			return nil
		default:
			// Read one byte at a time for real-time output
			n, err := file.Read(reader)
			if err != nil {
				// Small sleep to avoid busy loop
				time.Sleep(100 * time.Millisecond)
				continue
			}

			if n > 0 {
				char := string(reader[0])
				buffer += char

				// Output on newline
				if char == "\n" {
					colored := logs.ColorizeLogOutput(buffer)
					fmt.Print(colored)
					buffer = ""
				}
			}
		}
	}
}
