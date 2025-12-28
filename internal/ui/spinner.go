package ui

import (
	"fmt"
	"io"
	"os"
	"sync"
	"time"

	"golang.org/x/term"
)

// Spinner represents an ASCII loading animation
type Spinner struct {
	frames   []string
	message  string
	delay    time.Duration
	writer   io.Writer
	stopChan chan struct{}
	wg       sync.WaitGroup
	mu       sync.Mutex
	active   bool
	enabled  bool
}

// NewSpinner creates a new spinner with a cube animation
func NewSpinner(message string) *Spinner {
	// Only enable spinner if stdout is a terminal
	enabled := term.IsTerminal(int(os.Stdout.Fd()))

	return &Spinner{
		frames: []string{
			"⣾", "⣽", "⣻", "⢿", "⡿", "⣟", "⣯", "⣷",
		},
		message:  message,
		delay:    80 * time.Millisecond,
		writer:   os.Stdout,
		stopChan: make(chan struct{}),
		enabled:  enabled,
	}
}

// Start begins the spinner animation
func (s *Spinner) Start() {
	if !s.enabled {
		return
	}

	s.mu.Lock()
	if s.active {
		s.mu.Unlock()
		return
	}
	s.active = true
	s.mu.Unlock()

	s.wg.Add(1)
	go s.animate()
}

// Stop ends the spinner animation
func (s *Spinner) Stop() {
	if !s.enabled {
		return
	}

	s.mu.Lock()
	if !s.active {
		s.mu.Unlock()
		return
	}
	s.mu.Unlock()

	close(s.stopChan)
	s.wg.Wait()

	// Clear the line
	fmt.Fprintf(s.writer, "\r\033[K")
}

// UpdateMessage updates the spinner message
func (s *Spinner) UpdateMessage(message string) {
	s.mu.Lock()
	s.message = message
	s.mu.Unlock()
}

// animate runs the spinner animation loop
func (s *Spinner) animate() {
	defer s.wg.Done()

	frameIndex := 0
	for {
		select {
		case <-s.stopChan:
			return
		default:
			s.mu.Lock()
			frame := s.frames[frameIndex]
			message := s.message
			s.mu.Unlock()

			fmt.Fprintf(s.writer, "\r%s %s", frame, message)
			frameIndex = (frameIndex + 1) % len(s.frames)

			time.Sleep(s.delay)
		}
	}
}

// Success prints a success message after stopping the spinner
func (s *Spinner) Success(message string) {
	s.Stop()
	if s.enabled {
		fmt.Fprintf(s.writer, "✓ %s\n", message)
	}
}

// Fail prints a failure message after stopping the spinner
func (s *Spinner) Fail(message string) {
	s.Stop()
	if s.enabled {
		fmt.Fprintf(s.writer, "✗ %s\n", message)
	}
}
