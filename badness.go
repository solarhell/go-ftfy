package ftfy

import (
	"regexp"
	"strings"
	"sync"
	"unicode/utf8"
)

var (
	badnessOnce sync.Once
	badnessRE   *regexp.Regexp
)

func getBadnessRE() *regexp.Regexp {
	badnessOnce.Do(func() {
		badnessRE = regexp.MustCompile(badnessPattern)
	})
	return badnessRE
}

// isPureASCII is a fast prefilter: pure ASCII text can never contain UTF-8 mojibake.
func isPureASCII(s string) bool {
	for i := range len(s) {
		if s[i] >= utf8.RuneSelf {
			return false
		}
	}
	return true
}

// hasBadnessCandidate is a fast O(N) prefilter (inspired by ftfy-rs) that rules out
// pure ASCII, CJK, and emoji text without running the full regex engine.
func hasBadnessCandidate(s string) bool {
	for _, r := range s {
		if r < utf8.RuneSelf {
			continue
		}
		if r <= 0x04FF || (r >= 0x2000 && r <= 0x25FF) || r == 0xF8FF || (r >= 0xFB00 && r <= 0xFB06) || r == utf8.RuneError {
			return true
		}
	}
	return false
}

// Badness counts the number of unlikely mojibake character sequences in s
// using python-ftfy 6.x's heuristic regex. A score > 0 indicates likely mojibake.
func Badness(s string) int {
	if s == "" || !hasBadnessCandidate(s) {
		return 0
	}
	return len(getBadnessRE().FindAllStringIndex(s, -1))
}

// IsBad reports whether s matches python-ftfy's mojibake heuristic regex.
//
// Note: IsBad is a fast heuristic signal and can occasionally fire on valid
// mixed-script text (e.g., accented Latin next to CJK punctuation). For
// high-precision detection, prefer IsMojibake, which verifies that the text is
// either invalid UTF-8, lossy mojibake (IsBad + U+FFFD), or actually repairable
// by FixEncoding.
func IsBad(s string) bool {
	if s == "" || !hasBadnessCandidate(s) {
		return false
	}
	return getBadnessRE().MatchString(s)
}

// IsMojibake reports whether s contains mojibake with high precision:
//   - invalid UTF-8 bytes, OR
//   - lossy mojibake (matches ftfy's badness heuristic AND contains U+FFFD), OR
//   - reversible mojibake (FixEncoding produces a strictly cleaner string).
func IsMojibake(s string) bool {
	if s == "" {
		return false
	}
	if !utf8.ValidString(s) {
		return true
	}
	if !hasBadnessCandidate(s) {
		return false
	}
	if !IsBad(s) {
		return false
	}
	if strings.ContainsRune(s, utf8.RuneError) {
		return true
	}
	return FixEncoding(s) != s
}
