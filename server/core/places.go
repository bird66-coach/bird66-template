package core

import (
	"slices"
	"strings"
)

// The places and the languages an operator can name. A code outside its list is refused:
// the pack's own rule reads a code's shape, and a closure of a place that does not exist
// would close nothing.

// countryCodes is the 249 countries of ISO 3166-1, by their two letters, copied from
// iso3166.tab of the IANA time zone database, release 2026f, which its header puts in the
// public domain. The country-unknown key is not a country and is not here.
const countryCodes = `
	AD AE AF AG AI AL AM AO AQ AR AS AT AU AW AX AZ BA BB BD BE
	BF BG BH BI BJ BL BM BN BO BQ BR BS BT BV BW BY BZ CA CC CD
	CF CG CH CI CK CL CM CN CO CR CU CV CW CX CY CZ DE DJ DK DM
	DO DZ EC EE EG EH ER ES ET FI FJ FK FM FO FR GA GB GD GE GF
	GG GH GI GL GM GN GP GQ GR GS GT GU GW GY HK HM HN HR HT HU
	ID IE IL IM IN IO IQ IR IS IT JE JM JO JP KE KG KH KI KM KN
	KP KR KW KY KZ LA LB LC LI LK LR LS LT LU LV LY MA MC MD ME
	MF MG MH MK ML MM MN MO MP MQ MR MS MT MU MV MW MX MY MZ NA
	NC NE NF NG NI NL NO NP NR NU NZ OM PA PE PF PG PH PK PL PM
	PN PR PS PT PW PY QA RE RO RS RU RW SA SB SC SD SE SG SH SI
	SJ SK SL SM SN SO SR SS ST SV SX SY SZ TC TD TF TG TH TJ TK
	TL TM TN TO TR TT TV TW TZ UA UG UM US UY UZ VA VC VE VG VI
	VN VU WF WS YE YT ZA ZM ZW
`

// languageCodes is the 183 two-letter codes of ISO 639-1, copied from the code table the
// Library of Congress publishes as the registration authority of ISO 639-2
// (ISO-639-2_utf-8.txt, read on 25 December 2026).
const languageCodes = `
	aa ab ae af ak am an ar as av ay az ba be bg bi bm bn bo br
	bs ca ce ch co cr cs cu cv cy da de dv dz ee el en eo es et
	eu fa ff fi fj fo fr fy ga gd gl gn gu gv ha he hi ho hr ht
	hu hy hz ia id ie ig ii ik io is it iu ja jv ka kg ki kj kk
	kl km kn ko kr ks ku kv kw ky la lb lg li ln lo lt lu lv mg
	mh mi mk ml mn mr ms mt my na nb nd ne ng nl nn no nr nv ny
	oc oj om or os pa pi pl ps pt qu rm rn ro ru rw sa sc sd se
	sg si sk sl sm sn so sq sr ss st su sv sw ta te tg th ti tk
	tl tn to tr ts tt tw ty ug uk ur uz ve vi vo wa wo xh yi yo
	za zh zu
`

// regionCodes is the regions of the four countries whose regions an operator can close one
// by one: ISO 3166-2's codes without the country. Anywhere else the operator closes the
// whole country.
var regionCodes = map[string]string{
	"AU": "ACT NSW NT QLD SA TAS VIC WA",
	"CA": "AB BC MB NB NL NS NT NU ON PE QC SK YT",
	"GB": "ENG NIR SCT WLS",
	"US": `AK AL AR AZ CA CO CT DC DE FL GA HI IA ID IL IN KS KY LA MA MD ME MI MN MO MS MT
		NC ND NE NH NJ NM NV NY OH OK OR PA RI SC SD TN TX UT VA VT WA WI WV WY`,
}

var (
	countries = strings.Fields(countryCodes)
	languages = strings.Fields(languageCodes)
	regions   = regionList()
)

// regionList is every region as its full code, in order.
func regionList() []string {
	var out []string
	for country, codes := range regionCodes {
		for _, code := range strings.Fields(codes) {
			out = append(out, country+"-"+code)
		}
	}
	slices.Sort(out)
	return out
}

// Countries returns the countries' codes, sorted.
func Countries() []string { return slices.Clone(countries) }

// Languages returns the languages' codes, sorted.
func Languages() []string { return slices.Clone(languages) }

// Regions returns the regions' full codes, sorted.
func Regions() []string { return slices.Clone(regions) }

func isCountry(code string) bool {
	_, ok := slices.BinarySearch(countries, code)
	return ok
}

func isLanguage(code string) bool {
	_, ok := slices.BinarySearch(languages, code)
	return ok
}

func isRegion(code string) bool {
	_, ok := slices.BinarySearch(regions, code)
	return ok
}
