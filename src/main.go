package main

import (
	"fmt"
	"os"
	"strings"
)

func main() {
	args := os.Args[1:]

	if len(args) == 0 {
		printHelp()
		os.Exit(0)
	}

	cmd := strings.ToLower(args[0])

	switch cmd {
	case "-v", "--version", "version":
		fmt.Printf("pindex %s\n", Version)
	case "-h", "--help", "help":
		printHelp()
	case "setup":
		path := "."
		if len(args) > 1 {
			path = args[1]
		}
		if err := cmdSetup(path); err != nil {
			fmt.Fprintf(os.Stderr, "error: %v\n", err)
			os.Exit(1)
		}
	case "index":
		path := "."
		singleFile := ""
		for i := 1; i < len(args); i++ {
			if args[i] == "--file" && i+1 < len(args) {
				singleFile = args[i+1]
				i++
			} else {
				path = args[i]
			}
		}
		if err := cmdIndex(path, singleFile); err != nil {
			fmt.Fprintf(os.Stderr, "error: %v\n", err)
			os.Exit(1)
		}
	case "check":
		path := "."
		if len(args) > 1 {
			path = args[1]
		}
		fresh, err := cmdCheck(path)
		if err != nil {
			fmt.Fprintf(os.Stderr, "error: %v\n", err)
			os.Exit(1)
		}
		if !fresh {
			os.Exit(1)
		}
	case "serve":
		path := "."
		if len(args) > 1 {
			path = args[1]
		}
		cmdServe(path)
	default:
		fmt.Fprintf(os.Stderr, "unknown command: %s\n", cmd)
		printHelp()
		os.Exit(1)
	}
}

func printHelp() {
	fmt.Printf(`pindex %s — AI-Friendly PureBasic Project Indexer

Usage:
  pindex setup [PATH]         Configure project, create .pb_index/
  pindex index [PATH]         Full rebuild of all indexes
  pindex index --file PATH    Incremental single-file re-index
  pindex check [PATH]         Freshness check (exit 0=fresh, 1=stale)
  pindex serve [PATH]         Watch mode (future)
  pindex -v, --version        Print version
  pindex -h, --help           Print this help
`, Version)
}
