package profile

import (
	"regexp"
	"unicode"
)

// ansiRe matches CSI escape sequences (colors, cursor movement, ...) and
// OSC sequences (hyperlinks, titles) embedded in the data. It is written
// as a raw string so the regexp package owns all escaping.
var ansiRe = regexp.MustCompile(
	`\x1b(?:\[[0-9;?]*[ -/]*[@-~]|\][^\x07\x1b]*(?:\x07|\x1b\\))`,
)

// Sanitize removes terminal escape sequences and control characters
// (except newlines) from s so profile content can be rendered safely.
func Sanitize(s string) string {
	s = ansiRe.ReplaceAllString(s, "")
	var b []rune
	for _, r := range s {
		if r == '\n' || (!unicode.IsControl(r) && r != 0x7f) {
			b = append(b, r)
		}
	}
	return string(b)
}
