package markdown

import (
	"strconv"
	"strings"
	"unicode"
)

// Slugger gives headings the anchors GitHub gives them, so the links the
// guides already have (seo.md#llmstxt, api.md#single-documents) keep
// working: lower case, every character but letters, digits, marks, "_",
// "-" and spaces dropped, spaces made hyphens, and -1, -2 after a repeat.
type Slugger struct{ seen map[string]int }

// Slug returns the anchor of a heading with this plain text.
func (s *Slugger) Slug(text string) string {
	if s.seen == nil {
		s.seen = map[string]int{}
	}
	base := Slug(text)
	n := s.seen[base]
	s.seen[base] = n + 1
	if n == 0 {
		return base
	}
	return base + "-" + strconv.Itoa(n)
}

// Slug returns GitHub's anchor for a heading, without the count of
// repeats.
func Slug(text string) string {
	var b strings.Builder
	for _, r := range strings.ToLower(strings.TrimSpace(text)) {
		switch {
		case r == ' ':
			b.WriteByte('-')
		case r == '-' || r == '_' || unicode.IsLetter(r) || unicode.IsDigit(r) || unicode.Is(unicode.M, r):
			b.WriteRune(r)
		}
	}
	return b.String()
}
