package main

import (
	"flag"
	"fmt"
	"os"

	"rcompressor/internal/core"
)

func main() {
	if len(os.Args) < 2 {
		core.PrintUsage()
		os.Exit(1)
	}

	cmd := os.Args[1]
	args := os.Args[2:]

	switch cmd {
	case "compress", "c":
		runCompress(args)
	case "decompress", "d":
		runDecompress(args)
	case "stats", "s":
		runStats(args)
	case "formats", "f":
		core.ListFormats()
	case "--help", "-h", "help":
		core.PrintUsage()
	default:
		fmt.Fprintf(os.Stderr, "Unknown command: %s\n\n", cmd)
		core.PrintUsage()
		os.Exit(1)
	}
}

func runCompress(args []string) {
	fs := flag.NewFlagSet("compress", flag.ExitOnError)
	format := fs.String("format", "", "Force a specific format (zip, tar, tar.gz, tar.bz2, gz, bz2, 7z, rar, lz4c)")
	fs.StringVar(format, "f", "", "Shorthand for --format")
	fs.Usage = func() {
		fmt.Println("Usage: rcompressor compress [--format <fmt>] <input> <output>")
		fs.PrintDefaults()
	}
	if err := fs.Parse(args); err != nil {
		os.Exit(1)
	}
	if fs.NArg() < 2 {
		fs.Usage()
		os.Exit(1)
	}
	if err := core.Compress(fs.Arg(0), fs.Arg(1), *format); err != nil {
		fmt.Fprintf(os.Stderr, "\nError: %v\n", err)
		os.Exit(1)
	}
}

func runDecompress(args []string) {
	fs := flag.NewFlagSet("decompress", flag.ExitOnError)
	format := fs.String("format", "", "Force a specific format")
	fs.StringVar(format, "f", "", "Shorthand for --format")
	fs.Usage = func() {
		fmt.Println("Usage: rcompressor decompress [--format <fmt>] <input> <output>")
		fs.PrintDefaults()
	}
	if err := fs.Parse(args); err != nil {
		os.Exit(1)
	}
	if fs.NArg() < 2 {
		fs.Usage()
		os.Exit(1)
	}
	if err := core.Decompress(fs.Arg(0), fs.Arg(1), *format); err != nil {
		fmt.Fprintf(os.Stderr, "\nError: %v\n", err)
		os.Exit(1)
	}
}

func runStats(args []string) {
	fs := flag.NewFlagSet("stats", flag.ExitOnError)
	fs.Usage = func() {
		fmt.Println("Usage: rcompressor stats <archive>")
	}
	if err := fs.Parse(args); err != nil {
		os.Exit(1)
	}
	if fs.NArg() < 1 {
		fs.Usage()
		os.Exit(1)
	}
	if err := core.ShowStats(fs.Arg(0)); err != nil {
		fmt.Fprintf(os.Stderr, "\nError: %v\n", err)
		os.Exit(1)
	}
}
