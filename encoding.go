package ftfy

import (
	"bytes"
	"strings"
	"unicode/utf16"
	"unicode/utf8"
)

// Step describes a single transformation applied while repairing text.
type Step struct {
	Action string // "encode", "decode", "transcode", or "apply"
	Name   string // codec or fixer name, e.g. "sloppy-windows-1252", "utf-8"
}

const maxEncodingFixIterations = 8

// FixEncoding repairs mojibake in s without applying formatting normalizations
// (such as uncurling quotes or unescaping HTML).
func FixEncoding(s string) string {
	fixed, _ := FixEncodingAndExplain(s)
	return fixed
}

// FixEncodingAndExplain repairs mojibake in s and returns the exact sequence of
// encoding/decoding steps applied.
func FixEncodingAndExplain(s string) (string, []Step) {
	if s == "" || isPureASCII(s) {
		return s, nil
	}

	cur := s
	var allSteps []Step
	for range maxEncodingFixIterations {
		next, steps := fixEncodingOnce(cur)
		if len(steps) == 0 || next == cur {
			break
		}
		cur = next
		allSteps = append(allSteps, steps...)
	}
	return cur, allSteps
}

func fixEncodingOnce(text string) (string, []Step) {
	// Only attempt encoding repair when text looks bad according to ftfy's heuristic.
	badBefore := Badness(text)
	if badBefore == 0 {
		return text, nil
	}

	// Find candidate single-byte encodings that can represent every rune in text.
	// Note: charmaps[len-1] is strict windows-1252, used separately for Latin-1 vs 1252.
	candidates := charmaps[:len(charmaps)-1]
	hasLatin1 := false
	for i := range candidates {
		c := &candidates[i]
		encoded, ok := c.encodeString(text)
		if !ok {
			continue
		}
		if c.name == "latin-1" {
			hasLatin1 = true
		}

		// Try restoring NBSP (0xA0) that was turned into ASCII space (0x20) inside UTF-8 sequences.
		restored := restoreByteA0(encoded)
		restoredChanged := !bytes.Equal(restored, encoded)

		decoded, decName, decOK := decodeUTF8OrVariants(restored)
		if !decOK || decoded == text {
			continue
		}

		// Accept repair only if it strictly improves badness.
		badAfter := Badness(decoded)
		if badAfter < badBefore {
			steps := []Step{{Action: "encode", Name: c.name}}
			if restoredChanged {
				steps = append(steps, Step{Action: "transcode", Name: "restore_byte_a0"})
			}
			steps = append(steps, Step{Action: "decode", Name: decName})
			return decoded, steps
		}
	}

	// Handle Latin-1 C1 control characters that were meant to be Windows-1252.
	if hasLatin1 {
		strict1252 := &charmaps[len(charmaps)-1]
		if _, ok := strict1252.encodeString(text); !ok {
			if raw, ok := charmaps[0].encodeString(text); ok {
				if decoded, ok := strict1252.decodeBytes(raw); ok && decoded != text {
					return decoded, []Step{
						{Action: "encode", Name: "latin-1"},
						{Action: "decode", Name: "windows-1252"},
					}
				}
			}
		}
	}

	// Fallback: replace stray C1 controls (U+0080..U+009F) with Windows-1252 equivalents.
	if fixed := fixC1Controls(text); fixed != text {
		return fixed, []Step{{Action: "transcode", Name: "fix_c1_controls"}}
	}

	return text, nil
}

func (c *charmapCodec) encodeString(s string) ([]byte, bool) {
	out := make([]byte, 0, len(s))
	for _, r := range s {
		b, ok := c.encode[r]
		if !ok {
			return nil, false
		}
		out = append(out, b)
	}
	return out, true
}

func (c *charmapCodec) decodeBytes(raw []byte) (string, bool) {
	var sb strings.Builder
	sb.Grow(len(raw) * 2)
	for _, b := range raw {
		r := c.decode[b]
		if r == noChar {
			return "", false
		}
		sb.WriteRune(r)
	}
	return sb.String(), true
}

// restoreByteA0 restores 0x20 (ASCII space) back to 0xA0 (NBSP) when it appears
// immediately after a known UTF-8 lead byte where 0xA0 would form a valid UTF-8 sequence.
func restoreByteA0(in []byte) []byte {
	var out []byte
	for i := 0; i < len(in); i++ {
		if in[i] == 0x20 && i > 0 {
			prev := in[i-1]
			switch prev {
			case 0xC2, 0xC3, 0xC5, 0xCE, 0xD0, 0xD9:
				if out == nil {
					out = append([]byte(nil), in...)
				}
				out[i] = 0xA0
			case 0xE2, 0xE3:
				if i+1 < len(in) && in[i+1] >= 0x80 && in[i+1] <= 0xBF {
					if out == nil {
						out = append([]byte(nil), in...)
					}
					out[i] = 0xA0
				}
			}
		}
	}
	if out == nil {
		return in
	}
	return out
}

// decodeUTF8OrVariants decodes standard UTF-8, or falls back to utf-8-variants
// (CESU-8 surrogate pairs + Java modified UTF-8 0xC0 0x80) when 0xED or 0xC0 is present.
func decodeUTF8OrVariants(b []byte) (string, string, bool) {
	if utf8.Valid(b) {
		return string(b), "utf-8", true
	}
	if bytes.IndexByte(b, 0xED) < 0 && bytes.IndexByte(b, 0xC0) < 0 {
		return "", "", false
	}
	if s, ok := decodeUTF8Variants(b); ok {
		return s, "utf-8-variants", true
	}
	return "", "", false
}

// decodeUTF8Variants decodes UTF-8 plus CESU-8 6-byte surrogate pairs and Java's 0xC0 0x80 null.
func decodeUTF8Variants(b []byte) (string, bool) {
	var sb strings.Builder
	sb.Grow(len(b))
	for i := 0; i < len(b); {
		if b[i] < 0x80 {
			sb.WriteByte(b[i])
			i++
			continue
		}
		// Java modified UTF-8 NUL: 0xC0 0x80
		if b[i] == 0xC0 && i+1 < len(b) && b[i+1] == 0x80 {
			sb.WriteByte(0)
			i += 2
			continue
		}
		// CESU-8 surrogate pair: ED [A0..AF] [80..BF] ED [B0..BF] [80..BF]
		if b[i] == 0xED && i+5 < len(b) &&
			b[i+1] >= 0xA0 && b[i+1] <= 0xAF && b[i+2] >= 0x80 && b[i+2] <= 0xBF &&
			b[i+3] == 0xED && b[i+4] >= 0xB0 && b[i+4] <= 0xBF && b[i+5] >= 0x80 && b[i+5] <= 0xBF {
			hi := rune(b[i]&0x0F)<<12 | rune(b[i+1]&0x3F)<<6 | rune(b[i+2]&0x3F)
			lo := rune(b[i+3]&0x0F)<<12 | rune(b[i+4]&0x3F)<<6 | rune(b[i+5]&0x3F)
			sb.WriteRune(utf16.DecodeRune(hi, lo))
			i += 6
			continue
		}
		r, size := utf8.DecodeRune(b[i:])
		if r == utf8.RuneError && size == 1 {
			return "", false
		}
		sb.WriteRune(r)
		i += size
	}
	return sb.String(), true
}

func fixC1Controls(s string) string {
	strict1252 := &charmaps[len(charmaps)-1]
	changed := false
	for _, r := range s {
		if r >= 0x80 && r <= 0x9F && strict1252.decode[byte(r)] != noChar {
			changed = true
			break
		}
	}
	if !changed {
		return s
	}
	var sb strings.Builder
	sb.Grow(len(s))
	for _, r := range s {
		if r >= 0x80 && r <= 0x9F {
			if repl := strict1252.decode[byte(r)]; repl != noChar {
				sb.WriteRune(repl)
				continue
			}
		}
		sb.WriteRune(r)
	}
	return sb.String()
}
