package main

import (
	"testing"
	"time"
)

func TestOpencodeString(t *testing.T) {
	var (
		hours = time.Now().Add(3 * time.Hour)
		days  = time.Now().Add(3 * 24 * time.Hour)
		weeks = time.Now().Add(20 * 24 * time.Hour)
	)
	tests := []struct {
		name        string
		status      opencode
		left, right string
	}{
		{
			name: "all sections",
			status: opencode{
				Claude: Claude{
					Session:   &window{Used: 5, Reset: hours},
					Weekly:    &window{Used: 30, Reset: days},
					ctxUsed:   2,
					ctxTokens: 18_000,
					termWidth: 100,
				},
				Monthly: &window{Used: 80, Reset: weeks},
			},
			left:  "SESSION: 5% (" + fmtTime(hours) + ") | WEEK: 30% (" + fmtTime(days) + ") | MONTH: 80% (" + fmtTime(weeks) + ")",
			right: "2% (18K)",
		},
		{
			name: "error replaces the limits",
			status: opencode{
				Claude: Claude{Session: &window{Used: 5, Reset: hours}, termWidth: 100},
				ErrMsg: new("AuthError — Unauthorized"),
			},
			left:  "ERROR: AuthError — Unauthorized",
			right: "0% (0)",
		},
		{
			name: "context while a reply is running",
			status: opencode{
				Claude: Claude{Session: &window{Used: 5, Reset: hours}, uncached: new(20_000), termWidth: 100},
			},
			left:  "SESSION: 5% (" + fmtTime(hours) + ")",
			right: "UPDATING…",
		},
		{
			name: "narrow terminal",
			status: opencode{
				Claude:  Claude{Session: &window{Used: 5, Reset: hours}, termWidth: 20},
				Monthly: &window{Used: 80, Reset: weeks},
			},
			left:  "SESSION: …",
			right: "0% (0)",
		},
		{
			name: "long error in a narrow terminal",
			status: opencode{
				Claude: Claude{termWidth: 30},
				ErrMsg: new("AuthError — Unauthorized"),
			},
			left:  "ERROR: AuthError — …",
			right: "0% (0)",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			checkLine(t, tt.status.String(), tt.left, tt.right, tt.status.termWidth)
		})
	}
}
