package main

import (
	"flag"
	"fmt"
	"os"
	"time"

	"cloudscan/internal/app"
	"cloudscan/internal/logging"
	"cloudscan/internal/model"
	"cloudscan/internal/util"
)

func main() {
	if len(os.Args) < 2 {
		usage()
		os.Exit(0)
	}

	switch os.Args[1] {
	case "scan":
		runScan(os.Args[2:])
	case "version", "--version", "-v":
		fmt.Printf("cloudscan %s\n", model.Version)
	case "help", "--help", "-h":
		usage()
	default:
		if len(os.Args[1]) > 0 && os.Args[1][0] == '-' {
			runScan(os.Args[1:])
			return
		}
		usage()
		os.Exit(1)
	}
}

func runScan(args []string) {
	util.PrintBanner()
	fs := flag.NewFlagSet("scan", flag.ExitOnError)
	domain := fs.String("domain", "", "Target domain (example.com)")
	outRoot := fs.String("out", "out", "Output directory root")
	depth := fs.Int("depth", 5, "Headless spider depth")
	maxPages := fs.Int("max-pages", 160, "Maximum pages to spider")
	timeout := fs.Int("timeout", 20, "Per-operation timeout in seconds")
	maxPermutations := fs.Int("max-permutations", 400, "Max candidate bucket names from domain × curated suffix list (~80 suffixes in data/fuzz.txt)")
	verbose := fs.Bool("verbose", false, "Enable debug logs")
	quiet := fs.Bool("quiet", true, "Only print errors (default: true)")
	_ = fs.Parse(args)

	if *domain == "" {
		fmt.Fprintln(os.Stderr, "error: -domain is required")
		os.Exit(1)
	}
	if *depth < 1 {
		*depth = 1
	}
	if *maxPages < 10 {
		*maxPages = 10
	}
	if *maxPermutations < 50 {
		*maxPermutations = 50
	}

	cfg := model.Config{
		Domain:          *domain,
		OutRoot:         *outRoot,
		Depth:           *depth,
		MaxPages:        *maxPages,
		Timeout:         time.Duration(*timeout) * time.Second,
		MaxPermutations: *maxPermutations,
		Verbose:         *verbose,
		Quiet:           *quiet,
	}

	logger := logging.New(cfg.Verbose, cfg.Quiet)
	result, paths, err := app.Run(cfg, logger)
	if err != nil {
		logger.Error(err.Error())
		os.Exit(1)
	}

	fmt.Print("\033[2J\033[H")
	util.PrintBanner()
	app.PrintSummary(result, paths)
}

func usage() {
	util.PrintBanner()
	fmt.Println("")
	fmt.Println("Usage:")
	fmt.Println("  cloudscan --help")
	fmt.Println("  cloudscan -domain example.com [flags]")
	fmt.Println("  cloudscan scan -domain example.com [flags]")
	fmt.Println("  cloudscan version")
	fmt.Println("")
	fmt.Println("Flags for scan:")
	fmt.Println("  -domain string           Target domain (required)")
	fmt.Println("  -out string              Output root directory (default: out)")
	fmt.Println("  -depth int               Headless spider depth (default: 5)")
	fmt.Println("  -max-pages int           Max pages to spider (default: 160)")
	fmt.Println("  -timeout int             Timeout seconds per operation (default: 20)")
	fmt.Println("  -max-permutations int    Max candidate names from curated suffix list (default: 400)")
	fmt.Println("  -verbose                 Enable debug logs")
	fmt.Println("  -quiet                   Only print errors (default: true)")
}
