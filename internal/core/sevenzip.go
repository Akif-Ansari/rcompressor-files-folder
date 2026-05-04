package core

import (
	"fmt"
	"os"
	"path/filepath"
)

type SevenZipFormat struct{}

func (s *SevenZipFormat) Name() string        { return "7Z" }
func (s *SevenZipFormat) Extensions() []string { return []string{".7z"} }
func (s *SevenZipFormat) CanCompress() bool   { return cmdAvailable("7z") }
func (s *SevenZipFormat) CanDecompress() bool { return cmdAvailable("7z") }
func (s *SevenZipFormat) Description() string {
	if cmdAvailable("7z") {
		return "7-Zip archive (7z binary found)"
	}
	return "7-Zip archive (requires: brew install p7zip)"
}

func (s *SevenZipFormat) Compress(inputPath, outputPath string) error {
	absInput, err := filepath.Abs(inputPath)
	if err != nil {
		return err
	}
	absOutput, err := filepath.Abs(outputPath)
	if err != nil {
		return err
	}
	// 7z a <output> <input>
	return runCmd("7z", "a", absOutput, absInput)
}

func (s *SevenZipFormat) Decompress(inputPath, outputPath string) error {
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
	// 7z x <input> -o<output>
	return runCmd("7z", "x", absInput, "-o"+absOutput, "-y")
}

func (s *SevenZipFormat) Stats(path string) error {
	absPath, err := filepath.Abs(path)
	if err != nil {
		return err
	}
	return runCmd("7z", "l", absPath)
}
