package main

import (
	"fmt"
	"slices"
	"strings"
	"time"
)

// label names a section of the status line.
type label string

const (
	lblCache   label = "CACHE"
	lblSession label = "SESSION"
	lblWeekly  label = "WEEK"
	lblMonthly label = "MONTH"
	lblNotice  label = "NOTICE"
	lblError   label = "ERROR"
)

// window is a usage limit or the prompt cache, nil when not reported.
// Fields are exported so they can be cached as JSON.
type window struct {
	Used  float64   // in %age
	Reset time.Time // when it resets, or expires for the cache
}

// view renders the window as "LABEL: 24% (9:00PM)", or "" when w is nil.
// A non-nil override replaces everything after the label.
func (w *window) view(lbl label, flipTint bool, override *string) string {
	switch {
	case override != nil:
		return fmt.Sprintf("%s: %s", lbl, *override)
	case w == nil:
		return ""
	default:
		return fmt.Sprintf("%s: %s (%s)", lbl, glamorize(w.Used, flipTint), white.Render(fmtTime(w.Reset)))
	}
}

// joinWindows joins the given views into a single string, separated by " | "
func joinWindows(views ...string) string {
	views = slices.DeleteFunc(views, func(v string) bool { return v == "" })
	return strings.Join(views, " | ")
}

// fmtTime returns the human-readable string representation of the reset time
func fmtTime(t time.Time) string {
	layout := "2-Jan"
	switch until := time.Until(t); {
	case until <= 24*time.Hour:
		layout = time.Kitchen
	case until <= 7*24*time.Hour:
		layout = "Mon"
	}
	return strings.ToUpper(t.Format(layout))
}
