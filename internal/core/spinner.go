package core

import (
	"fmt"
	"sync"
	"time"
)

var spinnerFrames = []string{"⠋", "⠙", "⠹", "⠸", "⠼", "⠴", "⠦", "⠧", "⠇", "⠏"}

// Spinner displays an animated terminal spinner while work happens in the foreground.
// Usage:
//
//	sp := NewSpinner("Compressing")
//	doWork()
//	sp.Done("Compressed")   // clears spinner, prints ✓
//	sp.Fail("Failed")       // clears spinner, prints ✗
type Spinner struct {
	msg         string
	progress    int64  // current progress in bytes
	total       int64  // total bytes to process (0 = unknown)
	fileCount   int64  // files processed
	totalFiles  int64  // total files (0 = unknown)
	stop        chan struct{}
	mu          sync.Mutex
	active      bool
	showPercent bool // whether to show percentage
}

// NewSpinner starts and returns a running spinner with the given message.
func NewSpinner(msg string) *Spinner {
	s := &Spinner{
		msg:    msg,
		stop:   make(chan struct{}),
		active: true,
	}
	go s.run()
	return s
}

func (s *Spinner) run() {
	ticker := time.NewTicker(80 * time.Millisecond)
	defer ticker.Stop()
	i := 0
	for {
		select {
		case <-s.stop:
			return
		case <-ticker.C:
			s.mu.Lock()
			msg := s.msg
			progress := s.progress
			total := s.total
			fileCount := s.fileCount
			totalFiles := s.totalFiles
			s.mu.Unlock()

			progressStr := ""
			if fileCount > 0 {
				progressStr = fmt.Sprintf("(%d files", fileCount)
				if totalFiles > 0 {
					progressStr = fmt.Sprintf("(%d/%d files", fileCount, totalFiles)
				}
				if progress > 0 {
					progressStr += fmt.Sprintf(" - %s)", humanSize(progress))
					if total > 0 {
						percent := (progress * 100) / total
						progressStr += fmt.Sprintf(" [%d%%]", percent)
					}
				} else {
					progressStr += ")"
				}
			}

			fmt.Printf("\r  %s  %s...  %s  ", spinnerFrames[i%len(spinnerFrames)], msg, progressStr)
			i++
		}
	}
}

// UpdateMsg changes the spinner message mid-run.
func (s *Spinner) UpdateMsg(msg string) {
	s.mu.Lock()
	s.msg = msg
	s.mu.Unlock()
}

// UpdateProgress updates the progress tracking information.
func (s *Spinner) UpdateProgress(bytesProcessed, totalBytes, filesProcessed, totalFilesCount int64) {
	s.mu.Lock()
	s.progress = bytesProcessed
	s.total = totalBytes
	s.fileCount = filesProcessed
	s.totalFiles = totalFilesCount
	s.mu.Unlock()
}

// AddToProgress increments the bytes and file count.
func (s *Spinner) AddToProgress(bytes int64) {
	s.mu.Lock()
	s.progress += bytes
	s.mu.Unlock()
}

// IncrementFileCount increments the file count.
func (s *Spinner) IncrementFileCount() {
	s.mu.Lock()
	s.fileCount++
	s.mu.Unlock()
}

// Done stops the spinner and prints a green-style success line.
func (s *Spinner) Done(msg string) {
	s.finish(fmt.Sprintf("  ✓  %s", msg))
}

// Fail stops the spinner and prints a failure line.
func (s *Spinner) Fail(msg string) {
	s.finish(fmt.Sprintf("  ✗  %s", msg))
}

func (s *Spinner) finish(line string) {
	if !s.active {
		return
	}
	s.active = false
	close(s.stop)
	// clear spinner line then print the result
	fmt.Printf("\r%-60s\r", "") // overwrite with spaces
	fmt.Println(line)
}
