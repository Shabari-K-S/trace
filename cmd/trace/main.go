package main

import (
	"fmt"
	"os"
	"strings"
	"time"

	"trace/internal/cli"
)

const version = "2.0.0"

const helpText = `Trace - Git-like environment versioning

Usage: trace <command> [options]

Commands:
  init                Initialize trace repository in current directory
  track <path>...     Add files or directories to tracking list
  snap <message>      Create a snapshot with the given message
  log [-n <count>]    Show commit history
  status              Show current environment drift from HEAD
  kill <port|pid>     Kill a process by Port or PID
  watch               Monitor for changes in real-time
  diff [ref | a b]    Compare working environment or two commits (supports HEAD~1, a..b)
  restore [options]   Restore tracked files to a previous state
  checkout <ref>      Switch to a branch or commit
  branch [name]       List, create, or delete branches
  export [options]    Export secret-free env schema & file hash manifest
  verify [manifest]   Verify local environment against a shared manifest

Restore Options:
  --commit <hash>     Restore from specific commit (default: HEAD)
  --no-backup         Don't create backup files before restoring
  <file>...           Restore only specific files

Export Options:
  -o, --output <path> Output file path (default: trace.manifest.json, '-' for stdout)
  --commit <ref>      Export from specific commit (default: HEAD)
  --working           Export from current working environment

Examples:
  trace init
  trace track .env config/
  trace snap "initial environment setup"
  trace log -n 5
  trace status
  trace diff HEAD~1
  trace diff HEAD~1 HEAD
  trace restore
  trace restore --commit abc123 .env
  trace branch staging
  trace checkout main
  trace export -o trace.manifest.json
  trace verify trace.manifest.json

Version: %s
`

func main() {
	if len(os.Args) < 2 {
		fmt.Printf(helpText, version)
		return
	}

	command := os.Args[1]
	args := os.Args[2:]

	var err error

	switch command {
	case "init":
		err = cli.Init()

	case "snap":
		message := strings.Join(args, " ")
		err = cli.Snap(message)

	case "log":
		count := 0
		for i, arg := range args {
			if arg == "-n" && i+1 < len(args) {
				fmt.Sscanf(args[i+1], "%d", &count)
				break
			}
		}
		err = cli.Log(count)

	case "watch":
		interval := 2 * time.Second
		for i, arg := range args {
			if (arg == "-i" || arg == "--interval") && i+1 < len(args) {
				if d, parseErr := time.ParseDuration(args[i+1]); parseErr == nil {
					interval = d
				} else {
					fmt.Printf("Invalid interval %s, using default 2s\n", args[i+1])
				}
				break
			}
		}
		err = cli.Watch(interval)

	case "track":
		err = cli.Track(args)

	case "status":
		err = cli.Status()

	case "kill":
		if len(args) < 1 {
			err = fmt.Errorf("usage: trace kill <port|pid>")
		} else {
			err = cli.Kill(args[0])
		}

	case "diff":
		switch {
		case len(args) >= 2:
			err = cli.DiffCommits(args[0], args[1])
		case len(args) == 1 && strings.Contains(args[0], ".."):
			parts := strings.SplitN(args[0], "..", 2)
			err = cli.DiffCommits(parts[0], parts[1])
		case len(args) == 1:
			err = cli.Diff(args[0])
		default:
			err = cli.Diff("")
		}

	case "restore":
		opts := cli.RestoreOptions{}
		var files []string
		for i := 0; i < len(args); i++ {
			switch args[i] {
			case "--commit":
				if i+1 < len(args) {
					opts.CommitRef = args[i+1]
					i++
				}
			case "--no-backup":
				opts.NoBackup = true
			default:
				files = append(files, args[i])
			}
		}
		opts.Files = files
		err = cli.Restore(opts)

	case "checkout":
		if len(args) < 1 {
			err = fmt.Errorf("usage: trace checkout <branch|commit>")
		} else {
			err = cli.Checkout(args[0])
		}

	case "branch":
		name := ""
		delete := false
		for i := 0; i < len(args); i++ {
			if args[i] == "-d" || args[i] == "--delete" {
				delete = true
			} else if name == "" {
				name = args[i]
			}
		}
		err = cli.Branch(name, delete)

	case "export":
		opts := cli.ExportOptions{}
		for i := 0; i < len(args); i++ {
			switch args[i] {
			case "-o", "--output":
				if i+1 < len(args) {
					opts.Output = args[i+1]
					i++
				}
			case "--commit":
				if i+1 < len(args) {
					opts.CommitRef = args[i+1]
					i++
				}
			case "--working":
				opts.Working = true
			}
		}
		err = cli.ExportManifest(opts)

	case "verify":
		manifestPath := ""
		if len(args) > 0 {
			manifestPath = args[0]
		}
		err = cli.VerifyManifest(manifestPath)

	case "help", "--help", "-h":
		fmt.Printf(helpText, version)
		return

	case "version", "--version", "-v":
		fmt.Println("trace version", version)
		return

	default:
		fmt.Printf("Unknown command: %s\n", command)
		fmt.Println("Run 'trace help' for usage information.")
		os.Exit(1)
	}

	if err != nil {
		fmt.Fprintf(os.Stderr, "Error: %v\n", err)
		os.Exit(1)
	}
}
