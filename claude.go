package main

import (
	"encoding/json/v2"
	"fmt"
	"os"
	"strconv"
	"time"
)

// Claude holds subset of schema that Claude injects through stdin.
// Pointer fields are nil when not reported.
// Exported fields are cached by opencode.
//
// For full schema details:
// https://code.claude.com/docs/en/statusline#full-json-schema
type Claude struct {
	Session   *window // 5hr window used in %age & resets at
	Weekly    *window // weekly limit used in %age & resets at
	cache     *window // cache hit ratio & expires at
	uncached  *int    // tokens to re-cache when cold, nil after compaction or tool clearing
	ctxUsed   float64 // context used in %age
	ctxTokens int     // token count filling the window
	termWidth int     // width for statusline rendering
}

// newClaude reads Claude Code's session JSON from stdin.
func newClaude() (Claude, error) {
	var s struct {
		ContextWindow struct {
			TotalInputTokens int     `json:"total_input_tokens"`
			UsedPercentage   float64 `json:"used_percentage"`
		} `json:"context_window"`
		PromptCache *struct {
			HitRatio            float64 `json:"hit_ratio"`
			ExpiresAt           int     `json:"expires_at"`
			RecacheTokensIfCold *int    `json:"recache_tokens_if_cold"`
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
	if err := json.UnmarshalRead(os.Stdin, &s); err != nil {
		return Claude{}, fmt.Errorf("decoding claude status json: %w", err)
	}

	c := Claude{
		ctxUsed:   s.ContextWindow.UsedPercentage,
		ctxTokens: s.ContextWindow.TotalInputTokens,
	}
	if s.PromptCache != nil {
		c.cache = &window{
			Used:  s.PromptCache.HitRatio * 100,
			Reset: time.Unix(int64(s.PromptCache.ExpiresAt), 0),
		}
		c.uncached = s.PromptCache.RecacheTokensIfCold
	}
	if s.RateLimits != nil {
		if s.RateLimits.FiveHour != nil {
			c.Session = &window{
				Used:  float64(s.RateLimits.FiveHour.UsedPercentage),
				Reset: time.Unix(int64(s.RateLimits.FiveHour.ResetsAt), 0),
			}
		}
		if s.RateLimits.SevenDay != nil {
			c.Weekly = &window{
				Used:  float64(s.RateLimits.SevenDay.UsedPercentage),
				Reset: time.Unix(int64(s.RateLimits.SevenDay.ResetsAt), 0),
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
func (c Claude) String() string {
	var (
		override, left string
		right          = c.ctx()
		cache          = c.cache.view(lblCache, true, nil)
		session        = c.Session.view(lblSession, false, nil)
		weekly         = c.Weekly.view(lblWeekly, false, nil)
	)

	if c.cache != nil && time.Until(c.cache.Reset) <= 0 {
		switch {
		case c.uncached != nil:
			override = fmt.Sprintf("%s (%s)", red.Render("COLD"), white.Render(formatTokens(*c.uncached)))
		case c.uncached == nil && c.ctxUsed == 0:
			override = fmt.Sprintf("%s (%s)", yellow.Render("COLD"), white.Render("COMPACT"))
		default: // old tool output got cleared
			override = fmt.Sprintf("%s (%s)", red.Render("COLD"), white.Render("TOOL-PRUNED"))
		}
		cache = c.cache.view(lblCache, true, &override)
	}

	left = join(cache, session, weekly)
	if left == "" {
		left = fmt.Sprintf("%s: %s", lblNotice, white.Render("Complete usage will appear after next prompt…"))
	}

	return padSections(c.termWidth, left, right)
}

func (c Claude) ctx() string {
	// zeros are sent while a reply is running; opencode specific.
	// uncached is nil after compaction, so this condition holds
	if c.ctxTokens == 0 && c.ctxUsed == 0 && c.uncached != nil {
		return "UPDATING…"
	}
	return fmt.Sprintf(
		"%s (%s)",
		glamorize(c.ctxUsed, false),
		white.Render(formatTokens(c.ctxTokens)),
	)
}
