package samples

import (
	"testing"

	"github.com/panniercms/pannier/schema"
)

// Every example the home page may show is code Pannier accepts: it
// compiles (it is in this package) and its collections make a registry.
func TestSamplesAreValid(t *testing.T) {
	for _, s := range All {
		if _, err := schema.NewRegistryWith(schema.LocaleSettings{Locales: []schema.Locale{{Code: "en"}, {Code: "fr"}}}, s.Collections...); err != nil {
			t.Errorf("%s: %v", s.Name, err)
		}
		code, err := s.Code()
		if err != nil || len(code) < 100 {
			t.Errorf("%s: %d characters, %v", s.Name, len(code), err)
		}
	}
}
