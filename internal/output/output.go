package output

import (
	"fmt"
	"os"
	"strings"
	"sync"

	"github.com/fatih/color"
	"github.com/mattn/go-isatty"
)

// Cached color enabled state - computed once
var (
	colorEnabled     bool
	colorEnabledOnce sync.Once
	colorEnabledInit bool
)

// Color definitions - initialized lazily
var (
	// Info - Blue for information/progress messages
	Info colorFunc

	// Success - Green for success messages
	Success colorFunc

	// Error - Red for error messages
	Error colorFunc

	// Warning - Yellow for warning messages
	Warning colorFunc

	// Highlight - Cyan for highlighted items (VM names, commands)
	Highlight colorFunc

	// BoldHighlight - Bold cyan for very important items
	BoldHighlight colorFunc
)

// colorFunc is a function that applies color formatting
type colorFunc func(a ...interface{}) string

// initColorFuncs initializes the color functions based on terminal capabilities
func initColorFuncs() {
	colorEnabledOnce.Do(func() {
		colorEnabled = checkColorEnabled()
		colorEnabledInit = true

		// Initialize color functions - ensure they're never nil
		if f := color.New(color.FgBlue).SprintFunc(); f != nil {
			Info = f
		} else {
			Info = func(a ...interface{}) string { return fmt.Sprint(a...) }
		}
		if f := color.New(color.FgGreen).SprintFunc(); f != nil {
			Success = f
		} else {
			Success = func(a ...interface{}) string { return fmt.Sprint(a...) }
		}
		if f := color.New(color.FgRed).SprintFunc(); f != nil {
			Error = f
		} else {
			Error = func(a ...interface{}) string { return fmt.Sprint(a...) }
		}
		if f := color.New(color.FgYellow).SprintFunc(); f != nil {
			Warning = f
		} else {
			Warning = func(a ...interface{}) string { return fmt.Sprint(a...) }
		}
		if f := color.New(color.FgCyan).SprintFunc(); f != nil {
			Highlight = f
		} else {
			Highlight = func(a ...interface{}) string { return fmt.Sprint(a...) }
		}
		if f := color.New(color.FgCyan, color.Bold).SprintFunc(); f != nil {
			BoldHighlight = f
		} else {
			BoldHighlight = func(a ...interface{}) string { return fmt.Sprint(a...) }
		}

		// Set NoColor AFTER initializing functions
		if !colorEnabled {
			color.NoColor = true
		}
	})
}

// checkColorEnabled determines if color output should be enabled
func checkColorEnabled() bool {
	// Check NO_COLOR environment variable
	if _, ok := os.LookupEnv("NO_COLOR"); ok {
		return false
	}
	// Check if output is a terminal
	return isatty.IsTerminal(os.Stdout.Fd())
}

// IsTerminal returns true if output is going to a terminal
func IsTerminal() bool {
	initColorFuncs()
	return isatty.IsTerminal(os.Stdout.Fd())
}

// IsColorEnabled returns true if colors should be used
// Respects NO_COLOR environment variable (https://no-color.org/)
func IsColorEnabled() bool {
	initColorFuncs()
	return colorEnabled
}

// EnsureColorEnabled sets up color output based on environment
func EnsureColorEnabled() {
	initColorFuncs()
}

// ensureColorEnabledInline ensures colors are enabled inline (for backward compatibility)
func ensureColorEnabledInline() {
	initColorFuncs()
}

// ResetColorState resets the color initialization state.
// This is primarily useful for testing.
func ResetColorState() {
	colorEnabledOnce = sync.Once{}
	colorEnabledInit = false
	colorEnabled = false
	color.NoColor = false
}

// Infof prints a formatted info message
func Infof(format string, args ...interface{}) {
	ensureColorEnabledInline()
	fmt.Print(Info(fmt.Sprintf(format, args...)))
}

// Infoln prints an info message with newline
func Infoln(args ...interface{}) {
	ensureColorEnabledInline()
	fmt.Println(Info(args...))
}

// Successf prints a formatted success message
func Successf(format string, args ...interface{}) {
	ensureColorEnabledInline()
	fmt.Print(Success(fmt.Sprintf(format, args...)))
}

// Successln prints a success message with newline
func Successln(args ...interface{}) {
	ensureColorEnabledInline()
	fmt.Println(Success(args...))
}

// Errorf prints a formatted error message
func Errorf(format string, args ...interface{}) {
	ensureColorEnabledInline()
	fmt.Fprint(os.Stderr, Error(fmt.Sprintf(format, args...)))
}

// Errorln prints an error message with newline to stderr
func Errorln(args ...interface{}) {
	ensureColorEnabledInline()
	fmt.Fprintln(os.Stderr, Error(args...))
}

// Warningf prints a formatted warning message
func Warningf(format string, args ...interface{}) {
	ensureColorEnabledInline()
	fmt.Print(Warning(fmt.Sprintf(format, args...)))
}

// Warningln prints a warning message with newline
func Warningln(args ...interface{}) {
	ensureColorEnabledInline()
	fmt.Println(Warning(args...))
}

// Highlightf prints a formatted highlighted message
func Highlightf(format string, args ...interface{}) {
	ensureColorEnabledInline()
	fmt.Print(Highlight(fmt.Sprintf(format, args...)))
}

// Highlightln prints a highlighted message with newline
func Highlightln(args ...interface{}) {
	ensureColorEnabledInline()
	fmt.Println(Highlight(args...))
}

// BoldHighlightf prints a formatted bold highlighted message
func BoldHighlightf(format string, args ...interface{}) {
	ensureColorEnabledInline()
	fmt.Print(BoldHighlight(fmt.Sprintf(format, args...)))
}

// BoldHighlightln prints a bold highlighted message with newline
func BoldHighlightln(args ...interface{}) {
	ensureColorEnabledInline()
	fmt.Println(BoldHighlight(args...))
}

// PrintTable prints a table with colored headers
func PrintTable(headers []string, rows [][]string) {
	ensureColorEnabledInline()

	// Calculate column widths
	colWidths := make([]int, len(headers))
	for i, h := range headers {
		colWidths[i] = len(h)
	}
	for _, row := range rows {
		for i, cell := range row {
			if len(cell) > colWidths[i] {
				colWidths[i] = len(cell)
			}
		}
	}

	// Print header
	headerLine := ""
	for i, h := range headers {
		if i > 0 {
			headerLine += "  "
		}
		headerLine += Highlight(h)
	}
	fmt.Println(headerLine)

	// Print separator
	sep := ""
	for i, w := range colWidths {
		if i > 0 {
			sep += "  "
		}
		sep += strings.Repeat("-", w)
	}
	fmt.Println(sep)

	// Print rows
	for _, row := range rows {
		rowLine := ""
		for i, cell := range row {
			if i > 0 {
				rowLine += "  "
			}
			rowLine += cell
		}
		fmt.Println(rowLine)
	}
}

// Fatal prints an error message and exits with code 1
func Fatal(args ...interface{}) {
	Errorln(args...)
	os.Exit(1)
}

// Fatalf prints a formatted error message and exits with code 1
func Fatalf(format string, args ...interface{}) {
	Errorf(format, args...)
	os.Exit(1)
}
