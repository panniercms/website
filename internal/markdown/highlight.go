package markdown

import (
	"html"
	"strings"
)

// Highlight writes code as HTML with quiet highlighting: comments in a
// muted tone (class c), strings (s) and keywords (k) set a little apart.
// It knows the few languages the guides use, and leaves any other text
// plain, escaped.
func Highlight(code, lang string) string {
	l := languages[normalise(lang)]
	if l == nil {
		return html.EscapeString(code)
	}
	var b strings.Builder
	i := 0
	plainFrom := 0
	flush := func(to int) {
		if to > plainFrom {
			writeWords(&b, code[plainFrom:to], l.keywords)
		}
	}
	for i < len(code) {
		rest := code[i:]
		if end := l.comment(rest, i == 0 || code[i-1] == '\n' || code[i-1] == ' ' || code[i-1] == '\t'); end > 0 {
			flush(i)
			span(&b, "c", rest[:end])
			i += end
			plainFrom = i
			continue
		}
		if end := l.str(rest); end > 0 {
			flush(i)
			span(&b, "s", rest[:end])
			i += end
			plainFrom = i
			continue
		}
		i++
	}
	flush(len(code))
	return b.String()
}

func span(b *strings.Builder, class, text string) {
	b.WriteString(`<span class="` + class + `">`)
	b.WriteString(html.EscapeString(text))
	b.WriteString(`</span>`)
}

// writeWords writes plain code, its keywords in a span.
func writeWords(b *strings.Builder, text string, keywords map[string]bool) {
	if len(keywords) == 0 {
		b.WriteString(html.EscapeString(text))
		return
	}
	start := -1
	for i := 0; i <= len(text); i++ {
		word := i < len(text) && isWord(text[i])
		switch {
		case word && start < 0:
			start = i
		case !word && start >= 0:
			w := text[start:i]
			// A keyword is a whole word, not part of a.b.c or x-y.
			prevDot := start > 0 && (text[start-1] == '.' || text[start-1] == '-')
			if keywords[w] && !prevDot {
				span(b, "k", w)
			} else {
				b.WriteString(html.EscapeString(w))
			}
			start = -1
		}
		if !word && i < len(text) {
			b.WriteString(html.EscapeString(text[i : i+1]))
		}
	}
}

func isWord(c byte) bool {
	return c == '_' || c >= 'a' && c <= 'z' || c >= 'A' && c <= 'Z' || c >= '0' && c <= '9'
}

type language struct {
	keywords map[string]bool
	// comment returns the length of a comment at the start of s, or 0;
	// lineStart says s starts a line or follows a space.
	comment func(s string, lineStart bool) int
	// str returns the length of a string at the start of s, or 0.
	str func(s string) int
}

func normalise(lang string) string {
	switch lang = strings.ToLower(strings.TrimSpace(lang)); lang {
	case "bash", "shell", "sh", "console", "dockerfile":
		return "sh"
	case "js", "jsx", "ts", "tsx", "javascript", "typescript":
		return "js"
	case "yml":
		return "yaml"
	}
	return lang
}

func words(s string) map[string]bool {
	m := map[string]bool{}
	for _, w := range strings.Fields(s) {
		m[w] = true
	}
	return m
}

func lineComment(prefix string) func(string, bool) int {
	return func(s string, lineStart bool) int {
		if !strings.HasPrefix(s, prefix) {
			return 0
		}
		if prefix == "#" && !lineStart {
			return 0
		}
		if i := strings.IndexByte(s, '\n'); i >= 0 {
			return i
		}
		return len(s)
	}
}

func cComment(s string, lineStart bool) int {
	if strings.HasPrefix(s, "/*") {
		if i := strings.Index(s[2:], "*/"); i >= 0 {
			return i + 4
		}
		return len(s)
	}
	return lineComment("//")(s, lineStart)
}

// quoted returns the length of a string opened by one of quotes, which ends
// at the same quote on the same line (backquotes may span lines).
func quoted(quotes string) func(string) int {
	return func(s string) int {
		if s == "" || !strings.ContainsRune(quotes, rune(s[0])) {
			return 0
		}
		q := s[0]
		for i := 1; i < len(s); i++ {
			switch {
			case s[i] == '\\' && q != '`':
				i++
			case s[i] == q:
				return i + 1
			case s[i] == '\n' && q != '`':
				return 0
			}
		}
		return 0
	}
}

var languages = map[string]*language{
	"go": {
		keywords: words("break case chan const continue default defer else fallthrough for func go goto if import interface map package range return select struct switch type var nil true false"),
		comment:  cComment,
		str:      quoted("\"`'"),
	},
	"js": {
		keywords: words("async await break case class const continue default delete do else export extends for from function if import in instanceof interface let new of return switch this throw try type typeof var while null undefined true false"),
		comment:  cComment,
		str:      quoted("\"'`"),
	},
	"sh": {
		keywords: words("cd export if then else fi for do done case esac in sudo FROM RUN COPY WORKDIR ENV USER ENTRYPOINT CMD EXPOSE ARG"),
		comment:  lineComment("#"),
		str:      quoted("\"'"),
	},
	"yaml": {comment: lineComment("#"), str: quoted("\"'")},
	"json": {keywords: words("true false null"), comment: func(string, bool) int { return 0 }, str: quoted("\"")},
	"sql": {
		keywords: words("SELECT FROM WHERE INSERT INTO VALUES UPDATE SET DELETE CREATE TABLE INDEX ON AND OR NOT NULL PRIMARY KEY ORDER BY LIMIT select from where insert into values update set delete create table index on and or not null"),
		comment:  lineComment("--"),
		str:      quoted("'"),
	},
	"html": {
		comment: func(s string, _ bool) int {
			if !strings.HasPrefix(s, "<!--") {
				return 0
			}
			if i := strings.Index(s, "-->"); i >= 0 {
				return i + 3
			}
			return len(s)
		},
		str: quoted("\""),
	},
	"http": {keywords: words("GET POST PUT PATCH DELETE HEAD OPTIONS"), comment: lineComment("#"), str: func(string) int { return 0 }},
}
