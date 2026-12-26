package feature_test

import (
	"encoding/json"
	"strings"
	"testing"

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
