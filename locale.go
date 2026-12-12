package pricing

import "golang.org/x/text/language"

// PreferredLanguage returns the first language in an Accept-Language header.
// It calls x/text's ParseAcceptLanguage, which is vulnerable in v0.3.5.
func PreferredLanguage(header string) string {
	tags, _, err := language.ParseAcceptLanguage(header)
	if err != nil || len(tags) == 0 {
		return "en"
	}
	return tags[0].String()
}
