// Package search finds sections of the guides: a small in-memory index,
// built when the site starts, ranked with BM25 over a section's guide
// title, heading, text and code, with a light English stemmer, prefixes
// while someone types, and near spellings for words the guides do not have.
// No outside service is asked.
package search

import (
	"html"
	"math"
	"sort"
	"strings"
	"unicode"
)

// Doc is a section to index.
type Doc struct {
	// Guide is the guide's title and Path its address; Section the
	// heading's text and Anchor its ID (both empty for the text before the
	// first heading).
	Guide, Path, Section, Anchor string
	Text, Code                   string
}

// URL is where the result leads.
func (d Doc) URL() string {
	if d.Anchor == "" {
		return d.Path
	}
	return d.Path + "#" + d.Anchor
}

// Field weights: a word in a guide's title or a heading says more than
// one in the text.
const (
	wGuide   = 3.0
	wSection = 4.0
	wText    = 1.0
	wCode    = 0.4
	k1       = 1.2
	b        = 0.75
)

type posting struct {
	doc int
	tf  float64 // weighted term frequency
}

// Index is a search index.
type Index struct {
	docs     []Doc
	lengths  []float64
	avgLen   float64
	postings map[string][]posting
	// words maps each stem to the words it was made from, for spelling
	// suggestions and highlighting.
	words map[string]map[string]int
	vocab []string // stems, sorted, for prefixes
}

// New indexes docs.
func New(docs []Doc) *Index {
	ix := &Index{docs: docs, postings: map[string][]posting{}, words: map[string]map[string]int{}}
	total := 0.0
	for i, d := range docs {
		tf := map[string]float64{}
		length := 0.0
		add := func(text string, w float64) {
			for _, word := range Words(text) {
				s := Stem(word)
				tf[s] += w
				length += w
				if ix.words[s] == nil {
					ix.words[s] = map[string]int{}
				}
				ix.words[s][word]++
			}
		}
		add(d.Guide, wGuide)
		add(d.Section, wSection)
		add(d.Text, wText)
		add(d.Code, wCode)
		for s, f := range tf {
			ix.postings[s] = append(ix.postings[s], posting{doc: i, tf: f})
		}
		ix.lengths = append(ix.lengths, length)
		total += length
	}
	if len(docs) > 0 {
		ix.avgLen = total / float64(len(docs))
	}
	for s := range ix.postings {
		ix.vocab = append(ix.vocab, s)
	}
	sort.Strings(ix.vocab)
	return ix
}

// Result is a section found.
type Result struct {
	Doc
	Score float64
	// Snippet is a part of the text around the words found, as HTML with
	// them in <mark>.
	Snippet string
}

// Answer is what a search found.
type Answer struct {
	Query   string
	Results []Result
	// Corrected is the query as the index understood it, when it read a
	// word the guides do not have as one they do: "uplaod" as "upload".
	Corrected string
}

// Search finds the sections that best match the query, at most limit.
// The last word may be the start of a word, for searching as one types.
func (ix *Index) Search(query string, limit int) Answer {
	ans := Answer{Query: strings.TrimSpace(query)}
	words := Words(query)
	if len(words) == 0 || len(ix.docs) == 0 {
		return ans
	}
	if len(words) > 8 {
		words = words[:8]
	}
	var terms [][]match
	corrected := make([]string, len(words))
	changed := false
	for i, w := range words {
		s := Stem(w)
		var ms []match
		if _, ok := ix.postings[s]; ok {
			ms = append(ms, match{s, 1})
		}
		last := i == len(words)-1
		if last && len(w) >= 2 {
			// Someone typing "passk" wants passkeys.
			for _, v := range ix.prefixed(w) {
				if v != s {
					ms = append(ms, match{v, 0.7})
				}
			}
		}
		corrected[i] = w
		if len(ms) == 0 && len(w) >= 4 {
			for _, v := range ix.near(s) {
				ms = append(ms, match{v, 0.8})
			}
			if len(ms) > 0 {
				corrected[i] = ix.word(ms[0].stem)
				changed = true
			}
		}
		terms = append(terms, ms)
	}
	if changed {
		ans.Corrected = strings.Join(corrected, " ")
	}
	scores := map[int]float64{}
	hits := map[int]int{}
	n := float64(len(ix.docs))
	for _, ms := range terms {
		seen := map[int]float64{}
		for _, m := range ms {
			ps := ix.postings[m.stem]
			idf := math.Log(1 + (n-float64(len(ps))+0.5)/(float64(len(ps))+0.5))
			for _, p := range ps {
				norm := p.tf * (k1 + 1) / (p.tf + k1*(1-b+b*ix.lengths[p.doc]/ix.avgLen))
				// A word counts once per query word, by its best match.
				seen[p.doc] = math.Max(seen[p.doc], m.weight*idf*norm)
			}
		}
		for d, s := range seen {
			scores[d] += s
			hits[d]++
		}
	}
	phrase := strings.ToLower(strings.Join(words, " "))
	var results []Result
	for d, s := range scores {
		// Sections with every word come first.
		cover := float64(hits[d]) / float64(len(terms))
		s *= cover * cover
		doc := ix.docs[d]
		if len(words) > 1 {
			lower := strings.ToLower(doc.Section + " " + doc.Text)
			if strings.Contains(lower, phrase) {
				s *= 1.6
			}
		}
		if strings.Contains(strings.ToLower(doc.Section), phrase) {
			s *= 1.3
		}
		// A guide about the words, such as Backups for "backup", goes
		// before a section of another guide that mentions them.
		if hasAll(doc.Guide, terms) {
			s *= 1.4
		}
		results = append(results, Result{Doc: doc, Score: s})
	}
	sort.Slice(results, func(i, j int) bool {
		if results[i].Score != results[j].Score {
			return results[i].Score > results[j].Score
		}
		return results[i].URL() < results[j].URL()
	})
	if len(results) > limit {
		results = results[:limit]
	}
	marks := map[string]bool{}
	for _, ms := range terms {
		for _, m := range ms {
			marks[m.stem] = true
		}
	}
	for i := range results {
		results[i].Snippet = snippet(results[i].Text, marks, 180)
	}
	ans.Results = results
	return ans
}

// match is a stem a query word matches, and how much it counts.
type match struct {
	stem   string
	weight float64
}

// hasAll reports whether text holds a match of every query word.
func hasAll(text string, terms [][]match) bool {
	stems := map[string]bool{}
	for _, w := range Words(text) {
		stems[Stem(w)] = true
	}
	for _, ms := range terms {
		found := false
		for _, m := range ms {
			found = found || stems[m.stem]
		}
		if !found {
			return false
		}
	}
	return true
}

// prefixed returns up to 20 stems that start with the word as typed.
func (ix *Index) prefixed(w string) []string {
	w = strings.ToLower(w)
	i := sort.SearchStrings(ix.vocab, w)
	var out []string
	for ; i < len(ix.vocab) && strings.HasPrefix(ix.vocab[i], w) && len(out) < 20; i++ {
		out = append(out, ix.vocab[i])
	}
	return out
}

// near returns the stems one or two edits from s (two for longer words),
// those in the most sections first.
func (ix *Index) near(s string) []string {
	most := 1
	if len(s) >= 7 {
		most = 2
	}
	type cand struct {
		stem string
		dist int
		df   int
	}
	var cs []cand
	for _, v := range ix.vocab {
		if abs(len(v)-len(s)) > most {
			continue
		}
		if d := distance(s, v, most); d <= most {
			cs = append(cs, cand{v, d, len(ix.postings[v])})
		}
	}
	sort.Slice(cs, func(i, j int) bool {
		if cs[i].dist != cs[j].dist {
			return cs[i].dist < cs[j].dist
		}
		return cs[i].df > cs[j].df
	})
	var out []string
	for i := 0; i < len(cs) && i < 3; i++ {
		out = append(out, cs[i].stem)
	}
	return out
}

// word returns the word a stem was most often made from.
func (ix *Index) word(stem string) string {
	best, n := stem, 0
	for w, c := range ix.words[stem] {
		if c > n || c == n && w < best {
			best, n = w, c
		}
	}
	return best
}

// distance is the Damerau–Levenshtein distance of a and b (transposing two
// letters is one edit), or more than most.
func distance(a, b string, most int) int {
	ra, rb := []rune(a), []rune(b)
	prev2 := make([]int, len(rb)+1)
	prev := make([]int, len(rb)+1)
	cur := make([]int, len(rb)+1)
	for j := range prev {
		prev[j] = j
	}
	for i := 1; i <= len(ra); i++ {
		cur[0] = i
		low := cur[0]
		for j := 1; j <= len(rb); j++ {
			cost := 1
			if ra[i-1] == rb[j-1] {
				cost = 0
			}
			cur[j] = min(prev[j]+1, cur[j-1]+1, prev[j-1]+cost)
			if i > 1 && j > 1 && ra[i-1] == rb[j-2] && ra[i-2] == rb[j-1] {
				cur[j] = min(cur[j], prev2[j-2]+1)
			}
			low = min(low, cur[j])
		}
		if low > most {
			return most + 1
		}
		prev2, prev, cur = prev, cur, prev2
	}
	return prev[len(rb)]
}

func abs(n int) int {
	if n < 0 {
		return -n
	}
	return n
}

// Words splits text into lower-case words: letters and digits; "_url" and
// "pannier:backup" give "url", "pannier" and "backup".
func Words(text string) []string {
	return strings.FieldsFunc(strings.ToLower(text), func(r rune) bool {
		return !unicode.IsLetter(r) && !unicode.IsDigit(r)
	})
}

// stops are words too common to search by.
var stops = map[string]bool{"a": true, "an": true, "the": true, "of": true, "to": true, "and": true, "or": true, "in": true, "is": true, "it": true, "for": true, "on": true, "how": true, "do": true, "i": true}

// Stem cuts the endings English adds, so "uploads", "uploaded" and
// "uploading" are found by "upload", and "slashes" by "slash".
func Stem(w string) string {
	if stops[w] {
		return w
	}
	n := len(w)
	switch {
	case n > 5 && strings.HasSuffix(w, "ies"):
		return w[:n-3] + "y"
	case n > 4 && (strings.HasSuffix(w, "shes") || strings.HasSuffix(w, "ches") || strings.HasSuffix(w, "sses") || strings.HasSuffix(w, "xes")):
		return w[:n-2]
	case n > 3 && strings.HasSuffix(w, "s") && !strings.HasSuffix(w, "ss") && !strings.HasSuffix(w, "us") && !strings.HasSuffix(w, "is"):
		return w[:n-1]
	case n > 5 && strings.HasSuffix(w, "ing"):
		return undouble(w[:n-3])
	case n > 4 && strings.HasSuffix(w, "ed") && !strings.HasSuffix(w, "eed"):
		return undouble(w[:n-2])
	}
	return w
}

// undouble turns "stopp" (from "stopped") back into "stop".
func undouble(w string) string {
	n := len(w)
	if n > 3 && w[n-1] == w[n-2] && !strings.ContainsRune("lsz", rune(w[n-1])) {
		return w[:n-1]
	}
	return w
}

// snippet returns about n characters of text around the marked words, as
// HTML.
func snippet(text string, marks map[string]bool, n int) string {
	if text == "" {
		return ""
	}
	runes := []rune(text)
	// Find the first marked word.
	start := 0
	lower := strings.ToLower(text)
	if len(lower) != len(text) {
		lower = ""
	}
	for _, w := range scanWords(lower) {
		if marks[Stem(w.word)] {
			start = len([]rune(lower[:w.start]))
			break
		}
	}
	from := max(0, start-n/3)
	to := min(len(runes), from+n)
	// Begin and end at a word.
	for from > 0 && from < len(runes) && !unicode.IsSpace(runes[from-1]) {
		from++
	}
	for to < len(runes) && !unicode.IsSpace(runes[to]) {
		to++
	}
	part := string(runes[from:to])
	var b strings.Builder
	if from > 0 {
		b.WriteString("… ")
	}
	last := 0
	lowerPart := strings.ToLower(part)
	if len(lowerPart) != len(part) {
		lowerPart = ""
	}
	for _, w := range scanWords(lowerPart) {
		if !marks[Stem(w.word)] {
			continue
		}
		b.WriteString(html.EscapeString(part[last:w.start]))
		b.WriteString("<mark>" + html.EscapeString(part[w.start:w.end]) + "</mark>")
		last = w.end
	}
	b.WriteString(html.EscapeString(part[last:]))
	if to < len(runes) {
		b.WriteString(" …")
	}
	return b.String()
}

type span struct {
	word       string
	start, end int
}

// scanWords returns the words of a lower-case text with their byte
// offsets, which match the original text's (lower-casing keeps the
// lengths of the guides' letters).
func scanWords(s string) []span {
	var out []span
	start := -1
	for i, r := range s {
		word := unicode.IsLetter(r) || unicode.IsDigit(r)
		if word && start < 0 {
			start = i
		}
		if !word && start >= 0 {
			out = append(out, span{s[start:i], start, i})
			start = -1
		}
	}
	if start >= 0 {
		out = append(out, span{s[start:], start, len(s)})
	}
	return out
}
