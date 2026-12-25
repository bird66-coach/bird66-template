package console

import (
	"bytes"
	"encoding/json"
	"errors"
	"io"
	"net/http"

	"mentor.example/server/app"
	"mentor.example/server/transport/surface"
)

// marketsBody is the Markets and safety tab's read: the draft's values beside the pack's
// rows, and what the forms need to know.
type marketsBody struct {
	RevisionID string `json:"revision_id"`

	Markets []marketBody `json:"markets"`
	Covered []string     `json:"covered"`
	Lacking []marketBody `json:"lacking"`

	Resources      []app.ResourceRow  `json:"crisis_resources"`
	PackResources  []app.ResourceRow  `json:"pack_resources"`
	Statements     []statementsBody   `json:"crisis_statements"`
	PackStatements []app.StatementSet `json:"pack_statements"`
	Closures       []closedBody       `json:"closures"`
	PackClosures   []closedBody       `json:"pack_closures"`

	BreakPrompt  numberBody `json:"break_prompt_minutes"`
	SpendCeiling numberBody `json:"spend_ceiling_usd"`

	Options       []settingBody `json:"options"`
	ApprovalWords []string      `json:"approval_list"`
	Floor         []floorBody   `json:"floor"`
	Refused       []refusedBody `json:"refused"`

	Countries []string `json:"countries"`
	Languages []string `json:"languages"`
	Regions   []string `json:"regions"`
	AgeBands  []string `json:"age_bands"`
}

type marketBody struct {
	Country  string `json:"country"`
	Covered  bool   `json:"covered"`
	Lacks    string `json:"lacks"`
	Language string `json:"language"`
	Closed   bool   `json:"closed"`
}

type statementsBody struct {
	app.StatementSet
	NeedsKey bool `json:"needs_key"`
}

type closedBody struct {
	Code          string   `json:"code"`
	AlreadyClosed bool     `json:"already_closed"`
	Profiles      []string `json:"profiles"`
	Citations     []string `json:"citations"`
}

type numberBody struct {
	Value   int `json:"value"`
	Least   int `json:"least"`
	Most    int `json:"most"`
	Default int `json:"default"`
}

type settingBody struct {
	ID      string   `json:"id"`
	Field   string   `json:"field"`
	Value   string   `json:"value"`
	Default string   `json:"default"`
	Words   []string `json:"words"`
	Reason  string   `json:"reason"`
}

type floorBody struct {
	ID     string `json:"id"`
	Reason string `json:"reason"`
}

type refusedBody struct {
	Field  string `json:"field"`
	Detail string `json:"detail"`
}

// each converts a list, and an absent one to an empty list, so the page never reads null.
func each[A, B any](in []A, as func(A) B) []B {
	out := make([]B, 0, len(in))
	for _, v := range in {
		out = append(out, as(v))
	}
	return out
}

func same[A any](v A) A { return v }

func (g *group) markets(w http.ResponseWriter, r *http.Request) {
	s, err := g.Write.Safety(r.Context())
	switch {
	case errors.Is(err, app.ErrChecksUnavailable):
		surface.Refuse(w, http.StatusServiceUnavailable, "checks_unavailable")
		return
	case err != nil:
		surface.Refuse(w, http.StatusServiceUnavailable, "store_unavailable")
		return
	}
	market := func(m app.Market) marketBody { return marketBody(m) }
	closed := func(c app.Closed) closedBody {
		b := closedBody(c)
		b.Profiles, b.Citations = each(c.Profiles, same), each(c.Citations, same)
		return b
	}
	surface.Reply(w, marketsBody{
		RevisionID: s.RevisionID,
		Markets:    each(s.Markets, market), Covered: each(s.Covered, same), Lacking: each(s.Lacking, market),
		Resources: each(s.Resources, same), PackResources: each(s.PackResources, same),
		Statements:     each(s.Statements, func(v app.Statements) statementsBody { return statementsBody(v) }),
		PackStatements: each(s.PackStatements, same),
		Closures:       each(s.Closures, closed), PackClosures: each(s.PackClosures, closed),
		BreakPrompt: numberBody(s.BreakPrompt), SpendCeiling: numberBody(s.SpendCeiling),
		Options: each(s.Options, func(o app.Option) settingBody {
			b := settingBody(o)
			b.Words = each(o.Words, same)
			return b
		}),
		ApprovalWords: each(s.ApprovalWords, same),
		Floor:         each(s.Floor, func(f app.FloorItem) floorBody { return floorBody(f) }),
		Refused:       each(s.Refused, func(l app.RefusedList) refusedBody { return refusedBody(l) }),
		Countries:     each(s.Countries, same), Languages: each(s.Languages, same), Regions: each(s.Regions, same), AgeBands: each(s.AgeBands, same),
	})
}

// decodeKnown decodes one JSON value and refuses a key its type does not have, at any depth.
func decodeKnown(raw []byte, v any) bool {
	dec := json.NewDecoder(bytes.NewReader(raw))
	dec.DisallowUnknownFields()
	if dec.Decode(v) != nil {
		return false
	}
	_, err := dec.Token()
	return err == io.EOF
}

// saveMarkets saves a value of the Markets and safety tab: a list for the fields that hold
// one, and a string for every other. A field no table holds is the write path's to refuse,
// whatever value came with it, so nothing here reads that value.
func (g *group) saveMarkets(w http.ResponseWriter, r *http.Request) {
	var body struct {
		Parent string          `json:"parent"`
		Field  string          `json:"field"`
		Value  json.RawMessage `json:"value"`
	}
	raw, err := io.ReadAll(r.Body)
	if err != nil || !decodeKnown(raw, &body) {
		surface.Refuse(w, http.StatusBadRequest, "bad_request")
		return
	}
	change := app.Change{Field: body.Field}
	list := map[string]any{
		"markets": &change.Markets, "crisis_resources": &change.Resources,
		"crisis_statements": &change.Statements, "closures": &change.Closures,
	}[body.Field]
	ok := false
	switch {
	case list != nil:
		ok = startsWith(body.Value, '[') && decodeKnown(body.Value, list)
	case !app.HasField(body.Field):
		ok = true
	default:
		ok = startsWith(body.Value, '"') && json.Unmarshal(body.Value, &change.Text) == nil
	}
	if !ok {
		surface.Refuse(w, http.StatusBadRequest, "bad_request")
		return
	}
	g.save(w, r, body.Parent, change)
}
