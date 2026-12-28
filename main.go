package main

import (
	"flag"
	"fmt"
	"log/slog"
	"net/http"
	"os"
	"runtime/debug"
	"strings"
	"time"
)

const binaryTitle = "ClaudeCode Statusline"

var version string

func init() {
	http.DefaultClient.Timeout = 5 * time.Second
	flag.BoolFunc("version", "print version and exit", func(s string) error {
		if version != "" {
			fmt.Printf("%s (%s)\n", version, binaryTitle)
			os.Exit(0)
		}
		if info, ok := debug.ReadBuildInfo(); ok && info.Main.Version != "" {
			fmt.Printf("%s (%s)\n", info.Main.Version, binaryTitle)
			os.Exit(0)
		}
		fmt.Printf("UNKNOWN (%s)\n", binaryTitle)
		os.Exit(0)
		return nil
	})
	flag.Parse()
}

func main() {
	cs, err := newClaude()
	if err != nil {
		slog.Error("failed to build claude status line", "error", err)
		os.Exit(1)
	}
	if strings.Contains(os.Getenv("ANTHROPIC_BASE_URL"), "opencode.ai/inference/go") {
		ocs, err := newOpencode(cs)
		if err != nil {
			slog.Error("failed to build opencode status line", "error", err)
			os.Exit(1)
		}
		fmt.Print(ocs)
		return
	}
	fmt.Print(cs)
}
