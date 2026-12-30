package main

import (
	"strings"
	"testing"
	"time"

	"github.com/charmbracelet/x/ansi"
)

func TestClaudeString(t *testing.T) {
	var (
		hours   = time.Now().Add(3 * time.Hour)
		days    = time.Now().Add(3 * 24 * time.Hour)
		expired = time.Now().Add(-time.Minute)
	)
	tests := []struct {
		name        string
		status      Claude
		left, right string
	}{
		{
			name: "all sections",
			status: Claude{
				cache:     &window{Used: 91, Reset: hours},
				Session:   &window{Used: 24, Reset: hours},
				Weekly:    &window{Used: 41, Reset: days},
				ctxUsed:   8,
				ctxTokens: 80_000,
				termWidth: 100,
			},
			left:  "CACHE: 91% (" + fmtTime(hours) + ") | SESSION: 24% (" + fmtTime(hours) + ") | WEEK: 41% (" + fmtTime(days) + ")",
			right: "8% (80K)",
		},
		{
			name:   "expired cache",
			status: Claude{cache: &window{Used: 91, Reset: expired}, uncached: new(45_000), ctxUsed: 5, ctxTokens: 45_000, termWidth: 100},
			left:   "CACHE: COLD (45K)",
			right:  "5% (45K)",
		},
		{
			name:   "rounded token counts",
			status: Claude{cache: &window{Used: 91, Reset: expired}, uncached: new(62_570), ctxUsed: 99, ctxTokens: 999_600, termWidth: 100},
			left:   "CACHE: COLD (63K)",
			right:  "99% (1M)",
		},
		{
			name:   "expired cache after compaction",
			status: Claude{cache: &window{Used: 91, Reset: expired}, termWidth: 100},
			left:   "CACHE: COLD (COMPACT)",
		},
		{
			name:   "context after a full rewind",
			status: Claude{cache: &window{Used: 91, Reset: hours}, uncached: new(45_000), termWidth: 100},
			left:   "CACHE: 91% (" + fmtTime(hours) + ")",
		},
		{
			name:   "expired cache after tool clearing",
			status: Claude{cache: &window{Used: 91, Reset: expired}, ctxUsed: 8, ctxTokens: 80_000, termWidth: 100},
			left:   "CACHE: COLD (TOOL-PRUNED)",
			right:  "8% (80K)",
		},
		{
			name:   "nothing reported",
			status: Claude{termWidth: 100},
			left:   "NOTICE: Complete usage will appear after next prompt…",
		},
		{
			name: "narrow terminal",
			status: Claude{
				cache:     &window{Used: 91, Reset: expired},
				Session:   &window{Used: 24, Reset: hours},
				uncached:  new(45_000),
				ctxUsed:   5,
				ctxTokens: 45_000,
				termWidth: 30,
			},
			left:  "CACHE: COLD (45K)…",
			right: "5% (45K)",
		},
		{
			name:   "unknown width",
			status: Claude{Session: &window{Used: 24, Reset: hours}, ctxUsed: 8, ctxTokens: 80_000},
			left:   "SESSION: 24% (" + fmtTime(hours) + ")",
			right:  "8% (80K)",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			checkLine(t, tt.status.String(), tt.left, tt.right, tt.status.termWidth)
		})
	}
}

// checkLine checks that got has left and right at the ends of a line width wide,
// or joined when the width is unknown.
func checkLine(t *testing.T, got, left, right string, width int) {
	t.Helper()
	want := left + " | " + right
	if width > 0 {
		want = left + strings.Repeat(" ", width-ansi.StringWidth(left+right)) + right
	}
	if got = ansi.Strip(got); got != want {
		t.Errorf("\n got: %q\nwant: %q", got, want)
	}
}
