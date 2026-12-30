package commands

import (
	"context"
	"encoding/json"
	"maps"
	"slices"
	"strings"

	"go.laravel.com/console"
	"go.laravel.com/db"

	"github.com/panniercms/pannier"
	"github.com/panniercms/pannier/access"
	"github.com/panniercms/pannier/richtext"
	"github.com/panniercms/pannier/version"

	"panniercms.com/site/seed"
)

// replaced are the seed's pictures that were taken again, each under a new
// file name, as a file in the library never changes.
var replaced = map[string]string{
	"editor-light.webp": "editor-light-2.webp",
	"editor-dark.webp":  "editor-dark-2.webp",
	"site-phone.webp":   "site-phone-2.webp",
	"media-light.webp":  "media-light-2.webp",
	"media-dark.webp":   "media-dark-2.webp",
}

// reworded are the seed's words that changed since: where a field still has
// the old ones, exactly, it gets the new ones.
var reworded = []struct{ field, from, to string }{
	{"badge_text", "Pannier 0.6, on Laravel Go", "Pannier 0.7, on Laravel Go"},
	{"beta", "Pannier is in beta (0.6).", "Pannier is in beta (0.7)."},
	{"lede", "You define collections in Go; Pannier gives you the tables, a REST API, permissions and this admin, in one binary.",
		"Define collections in Go and get the tables, a REST API, permissions and an admin, in one binary."},
}

// added are the parts of the home page the seed gained since, each with the
// field that says whether the page ever had it, first. A page that never had
// the part gets the seed's; one whose editor emptied it stays without.
var added = [][]string{
	{"agents_heading", "agents_kicker", "agents_intro", "agents_split", "agents_note"},
}

// Pictures puts the pictures that were taken again on the home page where
// it still shows the old ones, the seed's newer words where it still has the
// old ones, and the parts the page has never had. The seed leaves a home page someone edited
// alone, and this changes nothing else on it: another picture an editor
// chose stays, and so does everything they wrote.
type Pictures struct{}

func (*Pictures) Name() string { return "site:pictures" }
func (*Pictures) Description() string {
	return "Show the seed's newer pictures and words on the home page, where it still has the older ones"
}

func (*Pictures) Run(ctx context.Context, c *console.Console) error {
	var rows []struct {
		Handle    string `db:"handle"`
		SubjectID string `db:"subject_id"`
	}
	if err := db.Table("pannier_seeds").Select("handle", "subject_id").
		WhereEq("seed", "site").WhereEq("subject", access.Media).GetInto(ctx, &rows); err != nil {
		return err
	}
	seeded := map[string]string{}
	for _, row := range rows {
		seeded[row.Handle] = row.SubjectID
	}
	newer := map[string]string{} // by the older picture's ID
	for from, to := range replaced {
		if seeded[from] != "" && seeded[to] != "" {
			newer[seeded[from]] = seeded[to]
		}
	}

	sys := pannier.From(ctx).System("Site content")
	page, err := sys.Collection("home").Draft(true).Limit(1).List(ctx)
	if err != nil || len(page.Items) == 0 {
		return err
	}
	home := page.Items[0]
	changed := map[string]any{}
	for _, field := range []string{"shot_light", "shot_dark", "phone"} {
		if id, ok := home[field].(string); ok && newer[id] != "" {
			changed[field] = newer[id]
		}
	}
	tour, swapped := swap(home["tour"], newer)
	if swapped {
		changed["tour"] = tour
	}
	for _, w := range reworded {
		value, ok, err := reword(home[w.field], w.from, w.to)
		if err != nil {
			return err
		}
		if ok {
			changed[w.field] = value
		}
	}
	id := home["id"].(string)
	if err := addParts(ctx, sys.Collection("home"), id, changed); err != nil {
		return err
	}
	if len(changed) == 0 {
		return nil
	}
	if _, err := sys.Collection("home").Update(ctx, id, changed); err != nil {
		return err
	}
	// Published too, unless an editor's unpublished changes would go with it.
	if home["_status"] == "published" {
		if _, err := sys.Collection("home").Publish(ctx, id); err != nil {
			return err
		}
	}
	c.Successf("The home page has the seed's newer %v.", slices.Sorted(maps.Keys(changed)))
	return nil
}

// addParts puts in changed the seed's fields of each part in added that no
// version of the home page has had.
func addParts(ctx context.Context, home *pannier.Query, id string, changed map[string]any) error {
	versions, err := home.Versions(ctx, id)
	if err != nil {
		return err
	}
	var seeded []map[string]any
	raw, err := seed.Files.ReadFile("content/home.json")
	if err != nil {
		return err
	}
	if err := json.Unmarshal(raw, &seeded); err != nil {
		return err
	}
	for _, fields := range added {
		if slices.ContainsFunc(versions, func(v version.Version) bool { return slices.Contains(v.Changed, fields[0]) }) {
			continue
		}
		for _, field := range fields {
			value := seeded[0][field]
			if field == "agents_note" { // rich text, which the seed writes as Markdown
				if value, err = richtext.FromMarkdown(value.(string), nil); err != nil {
					return err
				}
			}
			changed[field] = value
		}
	}
	return nil
}

// reword replaces from with to in a field's text, plain or rich, and says
// whether it was there.
func reword(value any, from, to string) (any, bool, error) {
	if s, ok := value.(string); ok {
		return strings.Replace(s, from, to, 1), strings.Contains(s, from), nil
	}
	doc, err := json.Marshal(value)
	if err != nil {
		return nil, false, err
	}
	text := strings.Replace(string(doc), from, to, 1)
	if text == string(doc) {
		return value, false, nil
	}
	var out any
	err = json.Unmarshal([]byte(text), &out)
	return out, true, err
}

// swap gives the tour's items their newer pictures, and says whether any had
// an older one.
func swap(items any, newer map[string]string) (out []any, swapped bool) {
	add := func(item map[string]any) {
		item = maps.Clone(item)
		for _, field := range []string{"image_light", "image_dark"} {
			if id, ok := item[field].(string); ok && newer[id] != "" {
				item[field], swapped = newer[id], true
			}
		}
		out = append(out, item)
	}
	switch list := items.(type) {
	case []any:
		for _, item := range list {
			if m, ok := item.(map[string]any); ok {
				add(m)
			}
		}
	case []map[string]any:
		for _, m := range list {
			add(m)
		}
	}
	return out, swapped
}
