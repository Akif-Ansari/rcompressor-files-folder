package core

import (
	"fmt"
	"os"
	"path/filepath"
)

// RAR creation requires the proprietary `rar` binary (brew install rar).
// Extraction uses `unrar` or `7z` (both can extract RAR).

type RarFormat struct{}

func (r *RarFormat) Name() string        { return "RAR" }
func (r *RarFormat) Extensions() []string { return []string{".rar"} }
func (r *RarFormat) CanCompress() bool   { return cmdAvailable("rar") }
func (r *RarFormat) CanDecompress() bool {
	return cmdAvailable("unrar") || cmdAvailable("7z")
}
func (r *RarFormat) Description() string {
	c := "no rar binary"
	if cmdAvailable("rar") {
		c = "rar binary found"
	}
	d := "no unrar/7z"
	if cmdAvailable("unrar") || cmdAvailable("7z") {
		d = "extractor found"
	}
	return fmt.Sprintf("RAR archive (compress: %s | decompress: %s)", c, d)
}

func (r *RarFormat) Compress(inputPath, outputPath string) error {
	absInput, err := filepath.Abs(inputPath)
	if err != nil {
		return err
	}
	absOutput, err := filepath.Abs(outputPath)
	if err != nil {
		return err
	}
	// rar a <output.rar> <input>
	return runCmd("rar", "a", absOutput, absInput)
}

func (r *RarFormat) Decompress(inputPath, outputPath string) error {
	absInput, err := filepath.Abs(inputPath)
	if err != nil {
		return err
	}
	if err := os.MkdirAll(outputPath, 0755); err != nil {
		return fmt.Errorf("cannot create output dir: %w", err)
	}
	absOutput, err := filepath.Abs(outputPath)
	if err != nil {
		return err
	}

	if cmdAvailable("unrar") {
		// unrar x <input> <output/>
		return runCmd("unrar", "x", "-o+", absInput, absOutput+string(os.PathSeparator))
	}
	if cmdAvailable("7z") {
		// 7z x <input> -o<output>
		return runCmd("7z", "x", absInput, "-o"+absOutput, "-y")
	}
	return fmt.Errorf(
		"no RAR extractor found\n" +
			"  macOS : brew install unrar   (or: brew install p7zip)",
	)
}

func (r *RarFormat) Stats(path string) error {
	absPath, _ := filepath.Abs(path)
	if cmdAvailable("unrar") {
		return runCmd("unrar", "l", absPath)
	}
	if cmdAvailable("7z") {
		return runCmd("7z", "l", absPath)
	}
	return fmt.Errorf("no RAR tool found — install unrar or p7zip")
}
