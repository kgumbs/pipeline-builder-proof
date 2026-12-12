package pricing

import "testing"

func TestPreferredLanguage(t *testing.T) {
	if got := PreferredLanguage("fr-CH, fr;q=0.9"); got != "fr-CH" {
		t.Fatalf("PreferredLanguage = %q; want fr-CH", got)
	}
}
