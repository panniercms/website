package commands

import (
	"context"
	"maps"
	"slices"

	"go.laravel.com/console"
	"go.laravel.com/db"

	"github.com/panniercms/pannier"
	"github.com/panniercms/pannier/access"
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

// Pictures puts the pictures that were taken again on the home page where
// it still shows the old ones. The seed leaves a home page someone edited
// alone, and this changes nothing else on it: another picture an editor
// chose stays, and so does everything they wrote.
type Pictures struct{}

func (*Pictures) Name() string { return "site:pictures" }
func (*Pictures) Description() string {
	return "Show the seed's newer pictures on the home page, where it still shows the older ones"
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
	if len(newer) == 0 {
		return nil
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
	if len(changed) == 0 {
		return nil
	}
	id := home["id"].(string)
	if _, err := sys.Collection("home").Update(ctx, id, changed); err != nil {
		return err
	}
	// Published too, unless an editor's unpublished changes would go with it.
	if home["_status"] == "published" {
		if _, err := sys.Collection("home").Publish(ctx, id); err != nil {
			return err
		}
	}
	c.Successf("The home page shows the newer pictures: %v.", slices.Sorted(maps.Keys(changed)))
	return nil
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
