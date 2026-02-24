package progress

import (
	"fmt"
	"os"
	"strings"
	"sync"
	"time"

	"github.com/user/vmdev/internal/output"
)

// QuietMode is a global flag that disables all progress output
var QuietMode = false

// isTTY checks if we're running in a terminal
func isTTY() bool {
	return output.IsTerminal()
}

// Spinner frames for indeterminate progress
var spinnerFrames = []string{"⠋", "⠙", "⠹", "⠸", "⠼", "⠴", "⠦", "⠧", "⠇", "⠏"}

// Spinner displays an animated spinner for indeterminate operations
type Spinner struct {
	message  string
	stopCh   chan struct{}
	wg       sync.WaitGroup
	mu       sync.Mutex
	running  bool
	frameIdx int
}

// NewSpinner creates a new spinner with the given message
func NewSpinner(message string) *Spinner {
	return &Spinner{
		message:  message,
		stopCh:   make(chan struct{}),
		running:  false,
		frameIdx: 0,
	}
}

// Start begins the spinner animation
func (s *Spinner) Start() {
	s.mu.Lock()
	if s.running {
		s.mu.Unlock()
		return
	}
	s.running = true
	s.stopCh = make(chan struct{})
	s.mu.Unlock()

	s.wg.Add(1)
	go func() {
		defer s.wg.Done()
		s.animate()
	}()
}

// Stop stops the spinner and clears the line
func (s *Spinner) Stop() {
	s.mu.Lock()
	if !s.running {
		s.mu.Unlock()
		return
	}
	s.running = false
	close(s.stopCh)
	s.mu.Unlock()

	s.wg.Wait()

	// Clear the spinner line if we were in a TTY
	if isTTY() && !QuietMode {
		fmt.Print("\r" + strings.Repeat(" ", getTerminalWidth()+len(s.message)+10) + "\r")
	}
}

// Message updates the spinner message
func (s *Spinner) Message(msg string) {
	s.mu.Lock()
	s.message = msg
	s.mu.Unlock()
}

func (s *Spinner) animate() {
	ticker := time.NewTicker(100 * time.Millisecond)
	defer ticker.Stop()

	for {
		select {
		case <-s.stopCh:
			return
		case <-ticker.C:
			s.mu.Lock()
			frame := spinnerFrames[s.frameIdx]
			s.frameIdx = (s.frameIdx + 1) % len(spinnerFrames)
			message := s.message
			s.mu.Unlock()

			if !QuietMode && isTTY() {
				fmt.Printf("\r%s %s", output.Info(frame), message)
			}
		}
	}
}

// ProgressBar displays a determinate progress bar
type ProgressBar struct {
	message string
	total   int
	current int
	stopCh  chan struct{}
	wg      sync.WaitGroup
	mu      sync.Mutex
	running bool
	width   int
}

// NewProgressBar creates a new progress bar
func NewProgressBar(message string, total int) *ProgressBar {
	width := 40
	if w := getTerminalWidth(); w > 20 {
		width = w - 30
		if width > 60 {
			width = 60
		}
	}
	return &ProgressBar{
		message: message,
		total:   total,
		width:   width,
		stopCh:  make(chan struct{}),
	}
}

// Start begins the progress bar display
func (p *ProgressBar) Start() {
	p.mu.Lock()
	if p.running {
		p.mu.Unlock()
		return
	}
	p.running = true
	p.stopCh = make(chan struct{})
	p.mu.Unlock()

	p.wg.Add(1)
	go func() {
		defer p.wg.Done()
		p.display()
	}()
}

// Stop stops the progress bar
func (p *ProgressBar) Stop() {
	p.mu.Lock()
	if !p.running {
		p.mu.Unlock()
		return
	}
	p.running = false
	close(p.stopCh)
	p.mu.Unlock()

	p.wg.Wait()

	// Clear the line
	if isTTY() && !QuietMode {
		fmt.Print("\r" + strings.Repeat(" ", getTerminalWidth()+20) + "\r")
	}
}

// Update increments the progress by the given amount
func (p *ProgressBar) Update(n int) {
	p.mu.Lock()
	p.current += n
	if p.current > p.total {
		p.current = p.total
	}
	p.mu.Unlock()
}

// Set sets the current progress to a specific value
func (p *ProgressBar) Set(n int) {
	p.mu.Lock()
	p.current = n
	if p.current > p.total {
		p.current = p.total
	}
	p.mu.Unlock()
}

func (p *ProgressBar) display() {
	ticker := time.NewTicker(200 * time.Millisecond)
	defer ticker.Stop()

	for {
		select {
		case <-p.stopCh:
			return
		case <-ticker.C:
			p.mu.Lock()
			current := p.current
			total := p.total
			message := p.message
			width := p.width
			p.mu.Unlock()

			if !QuietMode && isTTY() {
				p.render(current, total, message, width)
			}
		}
	}
}

func (p *ProgressBar) render(current, total int, message string, width int) {
	// Calculate percentage
	var percent float64
	if total > 0 {
		percent = float64(current) / float64(total) * 100
	} else {
		percent = 0
	}

	// Calculate filled and empty parts
	filled := int(float64(width) * float64(current) / float64(total))
	if filled > width {
		filled = width
	}
	empty := width - filled

	// Build the bar
	bar := "[" + strings.Repeat("=", filled) + strings.Repeat(" ", empty) + "]"

	// Format: message [====    ] XX%
	line := fmt.Sprintf("\r%s %s %5.1f%%", message, bar, percent)
	fmt.Print(output.Info(line))
}

// EstimateBuildProgress estimates progress based on template complexity
// Returns a total that represents the estimated "work units" for the build
func EstimateBuildProgress(runtimes []string, hasAI bool) int {
	// Base complexity
	base := 10

	// Add complexity for each runtime
	base += len(runtimes) * 5

	// Add complexity for AI provider (usually larger packages)
	if hasAI {
		base += 10
	}

	return base
}

// WithSpinner runs the given function with a spinner displayed
func WithSpinner(message string, fn func() error) error {
	spinner := NewSpinner(message)
	spinner.Start()
	err := fn()
	spinner.Stop()
	return err
}

// WithProgressBar runs the given function with a progress bar displayed
func WithProgressBar(message string, total int, fn func(*ProgressBar) error) error {
	bar := NewProgressBar(message, total)
	bar.Start()
	err := fn(bar)
	bar.Stop()
	return err
}

// getTerminalWidth returns the terminal width or default
func getTerminalWidth() int {
	width, err := getTerminalWidthImpl()
	if err != nil {
		return 80
	}
	return width
}

func getTerminalWidthImpl() (int, error) {
	// Try to get terminal size using environment variables
	if cols, ok := os.LookupEnv("COLUMNS"); ok {
		if n, ok := parseInt(cols); ok {
			return n, nil
		}
	}

	// Try using os.Getwd for a simple fallback
	return 80, nil
}

func parseInt(s string) (int, bool) {
	if s == "" {
		return 0, false
	}
	var n int
	for _, c := range s {
		if c < '0' || c > '9' {
			return 0, false
		}
		n = n*10 + int(c-'0')
	}
	return n, true
}

// SetQuietMode sets the global quiet mode flag
func SetQuietMode(quiet bool) {
	QuietMode = quiet
}

// IsQuietMode returns the current quiet mode setting
func IsQuietMode() bool {
	return QuietMode
}
