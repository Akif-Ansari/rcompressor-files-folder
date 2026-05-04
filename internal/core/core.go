package core

import (
	"fmt"
	"os"
	"strings"
	"time"
	"unicode/utf8"
)

// Format is the interface every compression format must implement.
type Format interface {
	Name() string
	Extensions() []string // first extension is the canonical one
	Compress(inputPath, outputPath string) error
	Decompress(inputPath, outputPath string) error
	CanCompress() bool
	CanDecompress() bool
	Description() string
}

var registry []Format

func init() {
	registry = []Format{
		&ZipFormat{},
		&TarFormat{},
		&TarGzFormat{},
		&TarBz2Format{},
		&GzFormat{},
		&Bz2Format{},
		&SevenZipFormat{},
		&RarFormat{},
		&LZ4CFormat{},
	}
}

// DetectFormat returns the Format matching the file extension, or nil.
// Checks multi-part extensions (e.g. .tar.gz) before single ones.
func DetectFormat(path string) Format {
	lower := strings.ToLower(path)
	// sort: longer extensions win (tar.gz before .gz)
	best := Format(nil)
	bestLen := 0
	for _, f := range registry {
		for _, ext := range f.Extensions() {
			if strings.HasSuffix(lower, ext) && len(ext) > bestLen {
				best = f
				bestLen = len(ext)
			}
		}
	}
	return best
}

// GetFormat looks up a format by name or extension string (e.g. "zip", ".zip", "tar.gz").
func GetFormat(name string) Format {
	name = strings.ToLower(strings.TrimPrefix(name, "."))
	for _, f := range registry {
		if strings.ToLower(f.Name()) == name {
			return f
		}
		for _, ext := range f.Extensions() {
			if strings.TrimPrefix(ext, ".") == name {
				return f
			}
		}
	}
	return nil
}

// Compress compresses inputPath to outputPath. formatOverride may be empty
// (auto-detect from output extension) or a format name like "zip".
func Compress(inputPath, outputPath, formatOverride string) error {
	f, err := resolveFormat(outputPath, formatOverride, true)
	if err != nil {
		return err
	}
	if !f.CanCompress() {
		return fmt.Errorf("format %s does not support creating archives — see `rcompressor formats`", f.Name())
	}
	start := time.Now()
	fmt.Printf("Format : %s\n", f.Name())
	fmt.Printf("Input  : %s\n", inputPath)
	fmt.Printf("Output : %s\n", outputPath)
	fmt.Println()

	if err := f.Compress(inputPath, outputPath); err != nil {
		return err
	}

	inInfo, _ := os.Stat(inputPath)
	outInfo, _ := os.Stat(outputPath)
	printCompressResult(inInfo, outInfo, time.Since(start))
	return nil
}

// Decompress decompresses inputPath to outputPath. formatOverride may be empty.
func Decompress(inputPath, outputPath, formatOverride string) error {
	f, err := resolveFormat(inputPath, formatOverride, false)
	if err != nil {
		return err
	}
	if !f.CanDecompress() {
		return fmt.Errorf("format %s does not support decompression — see `rcompressor formats`", f.Name())
	}
	start := time.Now()
	fmt.Printf("Format : %s\n", f.Name())
	fmt.Printf("Input  : %s\n", inputPath)
	fmt.Printf("Output : %s\n", outputPath)
	fmt.Println()

	if err := f.Decompress(inputPath, outputPath); err != nil {
		return err
	}

	fmt.Printf("\nDone in %v\n", time.Since(start).Round(time.Millisecond))
	return nil
}

// ShowStats prints information about a compressed file.
func ShowStats(path string) error {
	f := DetectFormat(path)
	if f == nil {
		return fmt.Errorf("cannot detect format for %q", path)
	}
	fi, err := os.Stat(path)
	if err != nil {
		return fmt.Errorf("cannot stat %s: %w", path, err)
	}

	fmt.Println()
	printBox("rcompressor — Archive Stats")
	fmt.Printf("  File    : %s\n", path)
	fmt.Printf("  Format  : %s\n", f.Name())
	fmt.Printf("  On disk : %s (%d bytes)\n", humanSize(fi.Size()), fi.Size())
	fmt.Println()

	if s, ok := f.(interface{ Stats(path string) error }); ok {
		return s.Stats(path)
	}
	return nil
}

// ListFormats prints all registered formats and their support status.
func ListFormats() {
	fmt.Println()
	printBox("Supported Formats")
	fmt.Printf("  %-12s  %-8s  %-8s  %-30s  %s\n", "Format", "Compress", "Decomp.", "Extensions", "Notes")
	fmt.Println("  " + strings.Repeat("─", 80))
	for _, f := range registry {
		c := checkMark(f.CanCompress())
		d := checkMark(f.CanDecompress())
		exts := strings.Join(f.Extensions(), "  ")
		fmt.Printf("  %-12s  %-8s  %-8s  %-30s  %s\n", f.Name(), c, d, exts, f.Description())
	}
	fmt.Println()
}

// PrintUsage prints the main help text.
func PrintUsage() {
	fmt.Print(`
rcompressor — multi-format compression tool

Usage:
  rcompressor compress   <input> <output>          Compress file or directory
  rcompressor decompress <input> <output>          Decompress archive
  rcompressor stats      <archive>                 Show compression stats
  rcompressor formats                              List all supported formats

Flags:
  -f, --format <fmt>   Force a specific format (zip, tar, tar.gz, tar.bz2,
                       gz, bz2, 7z, rar, lz4c)

Aliases:  c=compress  d=decompress  s=stats  f=formats

Examples:
  rcompressor c myfile.txt         myfile.zip
  rcompressor c myfile.txt         myfile.tar.gz
  rcompressor c myfolder/          archive.tar.bz2
  rcompressor c myfile.txt         myfile.bz2
  rcompressor c myfolder/          archive.7z       # requires 7z binary
  rcompressor d archive.tar.gz     restored/
  rcompressor d archive.zip        restored/
  rcompressor s archive.tar.gz
  rcompressor f
`)
}

// ─── internal helpers ────────────────────────────────────────────────────────

func resolveFormat(path, override string, forOutput bool) (Format, error) {
	if override != "" {
		f := GetFormat(override)
		if f == nil {
			return nil, fmt.Errorf("unknown format %q — run `rcompressor formats` to see supported formats", override)
		}
		return f, nil
	}
	f := DetectFormat(path)
	if f == nil {
		hint := "output"
		if !forOutput {
			hint = "input"
		}
		return nil, fmt.Errorf(
			"cannot detect format from %s path %q\n"+
				"  Use -f/--format to specify: rcompressor compress -f zip <input> <output>",
			hint, path,
		)
	}
	return f, nil
}

func printCompressResult(inInfo, outInfo os.FileInfo, elapsed time.Duration) {
	outSize := int64(0)
	if outInfo != nil {
		outSize = outInfo.Size()
	}
	fmt.Println("Compression complete!")
	if inInfo != nil && !inInfo.IsDir() {
		inSize := inInfo.Size()
		ratio := float64(inSize) / float64(outSize)
		saving := (1.0 - float64(outSize)/float64(inSize)) * 100.0
		fmt.Printf("  Original   : %s\n", humanSize(inSize))
		fmt.Printf("  Compressed : %s\n", humanSize(outSize))
		if saving > 0 {
			fmt.Printf("  Ratio      : %.2fx  (saved %.1f%%)\n", ratio, saving)
		} else {
			fmt.Printf("  Ratio      : %.2fx  (grew %.1f%% — incompressible data)\n", ratio, -saving)
		}
	} else {
		fmt.Printf("  Compressed : %s\n", humanSize(outSize))
	}
	fmt.Printf("  Time       : %v\n", elapsed.Round(time.Millisecond))
}

func checkMark(ok bool) string {
	if ok {
		return "yes"
	}
	return "no"
}

func printBox(title string) {
	line := strings.Repeat("─", utf8.RuneCountInString(title)+4)
	fmt.Printf("  ┌%s┐\n", line)
	fmt.Printf("  │  %s  │\n", title)
	fmt.Printf("  └%s┘\n", line)
}

