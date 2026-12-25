package core

import (
	"slices"
	"strings"
	"testing"
)

func TestThePlaces(t *testing.T) {
	for name, c := range map[string]struct {
		got  []string
		want int
	}{
		"countries": {Countries(), 249},
		"languages": {Languages(), 183},
		"regions":   {Regions(), 51 + 13 + 8 + 4},
	} {
		if len(c.got) != c.want {
			t.Errorf("%d %s, want %d", len(c.got), name, c.want)
		}
		if !slices.IsSorted(c.got) || len(slices.Compact(slices.Clone(c.got))) != len(c.got) {
			t.Errorf("the %s are not sorted and distinct", name)
		}
	}
	count := map[string]int{}
	for _, code := range Regions() {
		country, _, _ := strings.Cut(code, "-")
		count[country]++
		if !isCountry(country) || !packCodeRE.MatchString(code) {
			t.Errorf("%s is not a region of a country, or not of the pack's form", code)
		}
	}
	if count["US"] != 51 || count["CA"] != 13 || count["AU"] != 8 || count["GB"] != 4 || len(count) != 4 {
		t.Errorf("the regions by country are %v", count)
	}
	for _, code := range Countries() {
		if !packCountryRE.MatchString(code) {
			t.Errorf("%s is not of the pack's form", code)
		}
	}
	for _, code := range Languages() {
		if !packLanguageRE.MatchString(code) {
			t.Errorf("%s is not of the pack's form", code)
		}
	}
	// Each of the right shape, and none a place: GB is the code, ZZ is the country-unknown key.
	for _, code := range []string{"UK", "ZZ", "XX", "", "us"} {
		if isCountry(code) {
			t.Errorf("%q is taken for a country", code)
		}
	}
	for _, code := range []string{"US-XX", "DE-BY", "UK-ENG", "US"} {
		if isRegion(code) {
			t.Errorf("%q is taken for a region", code)
		}
	}
	if !isCountry("GB") || !isRegion("US-DC") || !isLanguage("fr") || isLanguage("zz") {
		t.Error("a real place or language is refused, or one that is none is taken")
	}
	Countries()[0], Languages()[0], Regions()[0] = "??", "??", "??"
	if Countries()[0] == "??" || Languages()[0] == "??" || Regions()[0] == "??" {
		t.Error("a caller can change the lists")
	}
}
