package feature_test

import (
	"encoding/json"
	"strings"
	"testing"

	"go.laravel.com/db"

	"github.com/panniercms/pannier"

	"panniercms.com/site/tests"
)

// site:pictures also brings the seed's newer words to a home page an editor
// has changed, where it still has the old ones, and keeps the editor's.
func TestTheNewerWordsReachAnEditedHomePage(t *testing.T) {
	client := tests.Seeded(t)
	ctx := client.Context()
	home := pannier.From(ctx).System("Maria").Collection("home")
	page, err := pannier.From(ctx).System("Maria").Single("home").Draft(true).Get(ctx)
	if err != nil {
		t.Fatal(err)
	}
	id := page["id"].(string)
	older, err := json.Marshal(page["beta"])
	if err != nil {
		t.Fatal(err)
	}
	var beta any
	if err := json.Unmarshal([]byte(strings.Replace(string(older), "in beta (0.7).", "in beta (0.6).", 1)), &beta); err != nil {
		t.Fatal(err)
	}
	if _, err := home.Update(ctx, id, map[string]any{
		"heading": "Maria's heading.", "lede": "Maria's introduction.", "badge_text": "Pannier 0.6, on Laravel Go", "beta": beta,
	}); err != nil {
		t.Fatal(err)
	}
	if _, err := home.Publish(ctx, id); err != nil {
		t.Fatal(err)
	}
	client.Get("/").AssertSee("in beta (0.6).")

	client.Command("site:pictures").AssertSuccessful()
	client.Get("/").AssertSee("Maria&#39;s heading.").AssertSee("Maria&#39;s introduction.").
		AssertSee("Pannier 0.7, on Laravel Go").AssertSee("in beta (0.7).").AssertDontSee("in beta (0.6)")
}

// A home page from before the part on coding agents gets it once, whoever
// edited the page; one whose editor emptied it stays without.
func TestANewPartReachesAnEditedHomePageOnce(t *testing.T) {
	client := tests.Seeded(t)
	ctx := client.Context()
	sys := pannier.From(ctx).System("Maria")
	home := sys.Collection("home")
	page, err := sys.Single("home").Draft(true).Get(ctx)
	if err != nil {
		t.Fatal(err)
	}
	id := page["id"].(string)
	const part = `id="agents"`
	save := func(values map[string]any) {
		t.Helper()
		if _, err := home.Update(ctx, id, values); err != nil {
			t.Fatal(err)
		}
		if _, err := home.Publish(ctx, id); err != nil {
			t.Fatal(err)
		}
	}
	empty := map[string]any{"heading": "Maria's heading.", "agents_kicker": nil, "agents_heading": nil, "agents_intro": nil, "agents_split": nil, "agents_note": nil}

	// Emptied by an editor: it stays away.
	save(empty)
	client.Command("site:pictures").AssertSuccessful()
	client.Get("/").AssertSee("Maria&#39;s heading.").AssertDontSee(part)

	// From before the part existed: no version names its fields.
	if _, err := db.Table("pannier_versions").WhereEq("subject", "home").Update(ctx, db.Values{"changed": `["heading"]`}); err != nil {
		t.Fatal(err)
	}
	client.Command("site:pictures").AssertSuccessful()
	client.Get("/").AssertSee("Maria&#39;s heading.").AssertSee(part).AssertSee("What is already there").AssertSee(`href="/guides/agents"`)

	// Once: emptied after that, it does not come back.
	save(empty)
	client.Command("site:pictures").AssertSuccessful()
	client.Get("/").AssertDontSee(part)
}
