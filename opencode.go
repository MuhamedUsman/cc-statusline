package main

import (
	"encoding/json/v2"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"time"

	"charm.land/lipgloss/v2"
	"github.com/charmbracelet/x/ansi"
)

const (
	ockey    = "OPENCODE_API_KEY"
	ocgo     = "https://opencode.ai/inference/go/v1/usage"
	cacheTTL = 10 * time.Second
)

var (
	cacheFile    string
	cacheEnabled bool
)

func init() {
	http.DefaultClient.Timeout = 5 * time.Second

	dir, err := os.UserCacheDir()
	if err != nil {
		slog.Error("failed to get user cache dir", "error", err)
		return // fallback: no-caching
	}
	dir = filepath.Join(dir, "cc-statusline")
	if err := os.MkdirAll(dir, 0o700); err != nil {
		slog.Error("failed to create cache dir", "error", err)
	}
	cacheFile = filepath.Join(dir, "cache.json")
	cacheEnabled = cacheFile != ""
}

// opencode extends the claude status with usage limits from the OpenCode Go API.
type opencode struct {
	Claude             // builds on Claude's status
	Monthly  *window   // monthly limit used in %age & resets at
	ErrMsg   *string   // set when the API replies with a 4xx
	CachedAt time.Time // internal bookkeeping
}

// newOpencode returns the OpenCode Go usage limits, from the cache when
// it is newer than cacheTTL, else from the API. A 4xx reply is kept in
// ErrMsg so it can be shown, any other failure is returned as an error.
func newOpencode(cs Claude) (opencode, error) {
	oc := opencode{Claude: cs}
	oc.cache = nil

	if cacheEnabled { // first read from cache
		if err := readCache(&oc); err == nil {
			if time.Since(oc.CachedAt) < cacheTTL {
				return oc, nil
			}
		} else {
			slog.Warn("failed to read cache", "error", err)
		}
	}

	req, err := http.NewRequest(http.MethodGet, ocgo, nil)
	if err != nil {
		return opencode{}, fmt.Errorf("creating request: %w", err)
	}
	req.Header.Set("Authorization", "Bearer "+os.Getenv(ockey))

	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return opencode{}, fmt.Errorf("sending request: %w", err)
	}
	defer func() { _ = resp.Body.Close() }()

	switch {
	case resp.StatusCode == http.StatusOK:
		oc.ErrMsg = nil // clear it as cache may contain an ErrMsg
		if err := decodeOpencode2xxResp(&oc, resp.Body); err != nil {
			return opencode{}, fmt.Errorf("decoding upstream response: %w", err)
		}
	case resp.StatusCode/100 == 4: // 4xx range
		decodeOpencode4xxResp(&oc, resp.Status, resp.Body)
	default:
		return opencode{}, fmt.Errorf("unexpected status code: %d", resp.StatusCode)
	}

	if cacheEnabled { // if all good, write cache
		oc.CachedAt = time.Now()
		if err := writeCache(oc); err != nil {
			slog.Warn("failed to write cache", "error", err)
		}
	}

	return oc, nil
}

// String returns the status as a formatted string.
// It joins the left & right parts with padding to fit the terminal width.
func (o opencode) String() string {
	var (
		pad     string
		session = o.Session.view(lblSession, false, nil)
		weekly  = o.Weekly.view(lblWeekly, false, nil)
		monthly = o.Monthly.view(lblMonthly, false, nil)
		right   = o.ctx() // 4 spaces
		left    = ansi.Truncate(joinWindows(session, weekly, monthly), o.termWidth-lipgloss.Width(right), "…")
	)
	if o.ErrMsg != nil {
		left = fmt.Sprintf("%s: %s", lblError, red.Render(*o.ErrMsg))
	}
	pad = strings.Repeat(" ", max(0, (o.termWidth-lipgloss.Width(left+right))))
	return left + pad + right
}

func decodeOpencode4xxResp(oc *opencode, respStatus string, r io.Reader) {
	var errMsg struct {
		Error struct {
			Type    string `json:"type"`
			Message string `json:"message"`
		} `json:"error"`
	}
	if err := json.UnmarshalRead(r, &errMsg); err != nil {
		errMsg.Error.Message = respStatus
	}
	if errMsg.Error.Type == "" {
		errMsg.Error.Type = "Unexpected"
	}
	oc.ErrMsg = new(errMsg.Error.Type + " — " + errMsg.Error.Message)

}

func decodeOpencode2xxResp(oc *opencode, r io.Reader) error {
	var s struct {
		Usage struct {
			Rolling struct {
				Status   string    `json:"status"`
				Percent  float64   `json:"percent"`
				ResetsAt time.Time `json:"resetsAt"`
			} `json:"rolling"`
			Weekly struct {
				Status   string    `json:"status"`
				Percent  float64   `json:"percent"`
				ResetsAt time.Time `json:"resetsAt"`
			} `json:"weekly"`
			Monthly struct {
				Status   string    `json:"status"`
				Percent  float64   `json:"percent"`
				ResetsAt time.Time `json:"resetsAt"`
			} `json:"monthly"`
		} `json:"usage"`
	}
	if err := json.UnmarshalRead(r, &s); err != nil {
		return fmt.Errorf("decoding upstream response: %w", err)
	}
	if s.Usage.Rolling.Status != "" {
		oc.Session = &window{
			Used:  s.Usage.Rolling.Percent,
			Reset: s.Usage.Rolling.ResetsAt.Local(),
		}
	}
	if s.Usage.Weekly.Status != "" {
		oc.Weekly = &window{
			Used:  s.Usage.Weekly.Percent,
			Reset: s.Usage.Weekly.ResetsAt.Local(),
		}
	}
	if s.Usage.Monthly.Status != "" {
		oc.Monthly = &window{
			Used:  s.Usage.Monthly.Percent,
			Reset: s.Usage.Monthly.ResetsAt.Local(),
		}
	}
	return nil
}

// readCache fills o with the last cached usage, however old it is.
func readCache(o *opencode) error {
	f, err := os.Open(cacheFile)
	if err != nil {
		return fmt.Errorf("opening cache file: %w", err)
	}
	defer func() { _ = f.Close() }()

	var oc opencode
	if err := json.UnmarshalRead(f, &oc); err != nil {
		return fmt.Errorf("decoding cache file: %w", err)
	}
	o.ErrMsg = oc.ErrMsg
	o.Session = oc.Session
	o.Weekly = oc.Weekly
	o.Monthly = oc.Monthly
	o.CachedAt = oc.CachedAt
	return nil
}

// writeCache replaces the cached usage with o.
func writeCache(o opencode) error {
	f, err := os.Create(cacheFile)
	if err != nil {
		return fmt.Errorf("creating cache file: %w", err)
	}
	defer func() { _ = f.Close() }()

	if err := json.MarshalWrite(f, &o); err != nil {
		return fmt.Errorf("writing cache file: %w", err)
	}
	return nil
}
