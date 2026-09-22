package main

import (
	"errors"
	"fmt"
	"io"
	"os"
	"strconv"
	"strings"
)

const usageText = `usage: diskguard <path> --max <percent>

Check a mount's used space and exit 1 when usage reaches the limit.
`

var errHelp = errors.New("help requested")

func main() {
	os.Exit(run(os.Args[1:], os.Stdout, os.Stderr))
}

func run(args []string, stdout, stderr io.Writer) int {
	path, maxPercent, err := parseArgs(args)
	if err != nil {
		if errors.Is(err, errHelp) {
			fmt.Fprint(stdout, usageText)
			return 0
		}
		fmt.Fprintf(stderr, "diskguard: %v\n", err)
		fmt.Fprint(stderr, usageText)
		return 2
	}

	result, err := Check(path, maxPercent)
	if err != nil {
		fmt.Fprintf(stderr, "diskguard: %v\n", err)
		return 2
	}
	fmt.Fprintln(stdout, result)
	if result.Exceeded {
		fmt.Fprintf(stderr, "diskguard: %s is over the %.1f%% limit\n", path, maxPercent)
		return 1
	}
	return 0
}

func parseArgs(args []string) (string, float64, error) {
	path := ""
	maxPercent := 85.0
	for i := 0; i < len(args); i++ {
		arg := args[i]
		switch {
		case arg == "-h" || arg == "--help":
			return "", 0, errHelp
		case arg == "--max":
			i++
			if i >= len(args) {
				return "", 0, errors.New("--max needs a value")
			}
			value, err := parsePercent(args[i])
			if err != nil {
				return "", 0, err
			}
			maxPercent = value
		case strings.HasPrefix(arg, "--max="):
			value, err := parsePercent(strings.TrimPrefix(arg, "--max="))
			if err != nil {
				return "", 0, err
			}
			maxPercent = value
		case strings.HasPrefix(arg, "-"):
			return "", 0, fmt.Errorf("unknown flag %q", arg)
		default:
			if path != "" {
				return "", 0, fmt.Errorf("unexpected argument %q", arg)
			}
			path = arg
		}
	}
	if path == "" {
		return "", 0, errors.New("missing path")
	}
	return path, maxPercent, nil
}

func parsePercent(raw string) (float64, error) {
	value, err := strconv.ParseFloat(raw, 64)
	if err != nil {
		return 0, fmt.Errorf("invalid max percent %q", raw)
	}
	if value <= 0 || value > 100 {
		return 0, errors.New("max percent must be greater than 0 and at most 100")
	}
	return value, nil
}
