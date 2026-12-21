package ftfy

import (
	"html"
	"regexp"
	"strings"
)

// Config controls which fixers FixText applies.
type Config struct {
	FixEncoding           bool
	UnescapeHTML          bool
	RemoveTerminalEscapes bool
	FixLineBreaks         bool
	RemoveControlChars    bool
	FixLatinLigatures     bool
	UncurlQuotes          bool
}

// DefaultConfig returns a Config matching python-ftfy's standard defaults.
func DefaultConfig() Config {
	return Config{
		FixEncoding:           true,
		UnescapeHTML:          true,
		RemoveTerminalEscapes: true,
		FixLineBreaks:         true,
		RemoveControlChars:    true,
		FixLatinLigatures:     true,
		UncurlQuotes:          true,
	}
}

// Option customizes a Config passed to FixText.
type Option func(*Config)

func WithUnescapeHTML(v bool) Option          { return func(c *Config) { c.UnescapeHTML = v } }
func WithUncurlQuotes(v bool) Option          { return func(c *Config) { c.UncurlQuotes = v } }
func WithFixLatinLigatures(v bool) Option     { return func(c *Config) { c.FixLatinLigatures = v } }
func WithFixLineBreaks(v bool) Option         { return func(c *Config) { c.FixLineBreaks = v } }
func WithRemoveTerminalEscapes(v bool) Option { return func(c *Config) { c.RemoveTerminalEscapes = v } }
func WithRemoveControlChars(v bool) Option    { return func(c *Config) { c.RemoveControlChars = v } }
func WithFixEncoding(v bool) Option           { return func(c *Config) { c.FixEncoding = v } }

// FixText applies the full configurable ftfy text-repair pipeline to s.
func FixText(s string, opts ...Option) string {
	cfg := DefaultConfig()
	for _, opt := range opts {
		if opt != nil {
			opt(&cfg)
		}
	}
	out := s
	if cfg.RemoveTerminalEscapes {
		out = RemoveTerminalEscapes(out)
	}
	if cfg.UnescapeHTML && !strings.Contains(out, "<") {
		out = UnescapeHTML(out)
	}
	if cfg.FixEncoding {
		out = FixEncoding(out)
	}
	if cfg.FixLineBreaks {
		out = FixLineBreaks(out)
	}
	if cfg.FixLatinLigatures {
		out = FixLatinLigatures(out)
	}
	if cfg.UncurlQuotes {
		out = UncurlQuotes(out)
	}
	if cfg.RemoveControlChars {
		out = RemoveControlChars(out)
	}
	return out
}

var (
	ansiRE       = regexp.MustCompile(`\x1b\[[0-9;]*[a-zA-Z]`)
	htmlEntityRE = regexp.MustCompile(`&(?:#[0-9]{1,7}|#[xX][0-9A-Fa-f]{1,6}|[A-Za-z][A-Za-z0-9]{1,23});`)
)

// RemoveTerminalEscapes strips ANSI color/control escape sequences.
func RemoveTerminalEscapes(s string) string {
	if !strings.ContainsRune(s, '\x1b') {
		return s
	}
	return ansiRE.ReplaceAllString(s, "")
}

// UnescapeHTML decodes unambiguous semicolon-terminated HTML entities.
func UnescapeHTML(s string) string {
	if !strings.ContainsRune(s, '&') {
		return s
	}
	return htmlEntityRE.ReplaceAllStringFunc(s, html.UnescapeString)
}

var lineBreakReplacer = strings.NewReplacer(
	"\r\n", "\n",
	"\r", "\n",
	"\u2028", "\n",
	"\u2029", "\n",
	"\u0085", "\n",
)

// FixLineBreaks converts CRLF, CR, U+2028, U+2029, and U+0085 to Unix \n.
func FixLineBreaks(s string) string {
	return lineBreakReplacer.Replace(s)
}

var ligatureReplacer = strings.NewReplacer(
	"ﬀ", "ff",
	"ﬁ", "fi",
	"ﬂ", "fl",
	"ﬃ", "ffi",
	"ﬄ", "ffl",
	"ﬅ", "st",
	"ﬆ", "st",
)

// FixLatinLigatures expands common Latin copy-paste ligatures (ﬁ -> fi, ﬂ -> fl, etc.).
func FixLatinLigatures(s string) string {
	return ligatureReplacer.Replace(s)
}

var quoteReplacer = strings.NewReplacer(
	"\u02bc", "'",
	"\u2018", "'",
	"\u2019", "'",
	"\u201a", "'",
	"\u201b", "'",
	"\u201c", `"`,
	"\u201d", `"`,
	"\u201e", `"`,
	"\u201f", `"`,
)

// UncurlQuotes replaces curly single/double quotation marks with straight ASCII quotes.
func UncurlQuotes(s string) string {
	return quoteReplacer.Replace(s)
}

// RemoveControlChars strips non-displayable control characters (preserving \t, \n, \f, \r).
func RemoveControlChars(s string) string {
	return strings.Map(func(r rune) rune {
		switch {
		case r >= 0x00 && r <= 0x08, r == 0x0B, r >= 0x0E && r <= 0x1F, r == 0x7F,
			r >= 0x206A && r <= 0x206F, r == 0xFEFF, r >= 0xFFF9 && r <= 0xFFFC:
			return -1
		default:
			return r
		}
	}, s)
}
