package main

import (
	"encoding/json/jsontext"
	"encoding/json/v2"
	"fmt"
	"os"
	"strconv"
	"strings"
	"time"

	"charm.land/lipgloss/v2"
	"github.com/charmbracelet/x/ansi"
)

// claude holds subset of schema that claude injects through stdin.
// Pointer fields are nil when not reported.
//
// For full schema details:
// https://code.claude.com/docs/en/statusline#full-json-schema
type claude struct {
	cache     *window // cache hit ratio & expires at
	session   *window // 5hr window used in %age & resets at
	weekly    *window // weekly limit used in %age & resets at
	ctxUsed   float64 // context used in %age
	ctxTokens int     // token count filling the window
	termWidth int     // width for statusline rendering
}

// newClaude reads Claude Code's session JSON from stdin.
func newClaude() (claude, error) {
	var s struct {
		ContextWindow struct {
			TotalInputTokens int     `json:"total_input_tokens"`
			UsedPercentage   float64 `json:"used_percentage"`
		} `json:"context_window"`
		PromptCache *struct {
			ExpiresAt int     `json:"expires_at"`
			HitRatio  float64 `json:"hit_ratio"`
		} `json:"prompt_cache"`
		RateLimits *struct {
			FiveHour *struct {
				UsedPercentage float64 `json:"used_percentage"`
				ResetsAt       int     `json:"resets_at"`
			} `json:"five_hour"`
			SevenDay *struct {
				UsedPercentage float64 `json:"used_percentage"`
				ResetsAt       int     `json:"resets_at"`
			} `json:"seven_day"`
		} `json:"rate_limits"`
	}
	if err := json.UnmarshalDecode(jsontext.NewDecoder(os.Stdin), &s); err != nil {
		return claude{}, fmt.Errorf("decoding claude status json: %w", err)
	}

	c := claude{
		ctxUsed:   s.ContextWindow.UsedPercentage,
		ctxTokens: s.ContextWindow.TotalInputTokens,
	}
	if s.PromptCache != nil {
		c.cache = &window{
			used:  s.PromptCache.HitRatio * 100,
			reset: time.Unix(int64(s.PromptCache.ExpiresAt), 0),
		}
	}
	if s.RateLimits != nil {
		if s.RateLimits.FiveHour != nil {
			c.session = &window{
				used:  float64(s.RateLimits.FiveHour.UsedPercentage),
				reset: time.Unix(int64(s.RateLimits.FiveHour.ResetsAt), 0),
			}
		}
		if s.RateLimits.SevenDay != nil {
			c.weekly = &window{
				used:  float64(s.RateLimits.SevenDay.UsedPercentage),
				reset: time.Unix(int64(s.RateLimits.SevenDay.ResetsAt), 0),
			}
		}
	}
	if w, err := strconv.Atoi(os.Getenv("COLUMNS")); err == nil {
		c.termWidth = max(0, w-4) // -4 for claude's padding
	}
	return c, nil
}

// String returns the status as a formatted string.
// It joins the left & right parts with padding to fit the terminal width.
func (c claude) String() string {
	var (
		left, pad string
		right     = c.ctx() // 4 spaces
		cache     = c.cache.view(lblCache, true, nil)
		session   = c.session.view(lblSession, false, nil)
		weekly    = c.weekly.view(lblWeekly, false, nil)
	)
	if c.cache != nil && time.Until(c.cache.reset) <= 0 {
		cache = c.cache.view(lblCache, true, new(red.Render("COLD")))
	}
	left = joinWindows(cache, session, weekly)
	if left == "" {
		left = fmt.Sprintf("%s: %s", lblNotice, white.Render("Complete usage will appear after next prompt…"))
	}
	left = ansi.Truncate(left, c.termWidth-lipgloss.Width(right), "…")

	pad = strings.Repeat(" ", max(0, (c.termWidth-lipgloss.Width(left+right))))
	return left + pad + right
}

func (c claude) ctx() string {
	return fmt.Sprintf(
		"    %s (%s)", // spaces for ease of readability
		glamorize(c.ctxUsed, false),
		white.Render(formatTokens(c.ctxTokens)),
	)
}
