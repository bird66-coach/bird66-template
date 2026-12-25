package console

import (
	"encoding/json"
	"net/http"

	"mentor.example/server/app"
	"mentor.example/server/transport/surface"
)

// The Vendors and processors tab: the parties this instance reaches and the processor terms
// recorded for each, saved one record at a time.

type processorsBody struct {
	RevisionID string       `json:"revision_id"`
	Parties    []partyBody  `json:"parties"`
	Options    []optionBody `json:"options"`
	Limits     struct {
		Records      int `json:"records"`
		Name         int `json:"name"`
		TermsVersion int `json:"terms_version"`
	} `json:"limits"`
}

type partyBody struct {
	Role       string       `json:"role"`
	Vendor     string       `json:"vendor"`
	Host       string       `json:"host"`
	InUse      bool         `json:"in_use"`
	Record     *recordBody  `json:"record"`
	RecordHost string       `json:"record_host"`
	Draft      standingBody `json:"draft"`
	Served     standingBody `json:"served"`
	Label      string       `json:"label"`
}

type recordBody struct {
	Name         string `json:"name"`
	TermsVersion string `json:"terms_version"`
	Training     string `json:"training"`
	HumanAccess  string `json:"human_access"`
	DPA          string `json:"dpa"`
	Retention    string `json:"retention"`
}

type standingBody struct {
	MayServe bool     `json:"may_serve"`
	Missing  []string `json:"missing"`
}

type optionBody struct {
	Role           string   `json:"role"`
	Vendor         string   `json:"vendor"`
	Training       []string `json:"training"`
	HumanAccess    []string `json:"human_access"`
	Retention      []string `json:"retention"`
	NeedsRetention bool     `json:"needs_retention"`
}

func (g *group) processors(w http.ResponseWriter, r *http.Request) {
	p, err := g.Processors(r.Context())
	if err != nil {
		surface.Refuse(w, http.StatusServiceUnavailable, "store_unavailable")
		return
	}
	body := processorsBody{
		RevisionID: p.RevisionID,
		Parties:    make([]partyBody, 0, len(p.Parties)), Options: make([]optionBody, 0, len(p.Options)),
	}
	for _, row := range p.Parties {
		body.Parties = append(body.Parties, partyBody{
			Role: row.Role, Vendor: row.Vendor, Host: row.Host, InUse: row.InUse,
			Record: (*recordBody)(row.Record), RecordHost: row.RecordHost,
			Draft: standingBody(row.Draft), Served: standingBody(row.Served), Label: row.Label,
		})
	}
	for _, o := range p.Options {
		body.Options = append(body.Options, optionBody(o))
	}
	body.Limits.Records, body.Limits.Name, body.Limits.TermsVersion = p.Limits.Records, p.Limits.Name, p.Limits.TermsVersion
	surface.Reply(w, body)
}

// saveProcessor saves one party's record, or with a null record removes it. Every object has
// exactly its own keys: a key left out would otherwise be read as an answer taken back. Of a key given twice the last is read.
func (g *group) saveProcessor(w http.ResponseWriter, r *http.Request) {
	var raw json.RawMessage
	if !surface.Decode(r, &raw) {
		surface.Refuse(w, http.StatusBadRequest, "bad_request")
		return
	}
	var parent, field string
	var value, record json.RawMessage
	var change app.ProcessorChange
	ok := object(raw, map[string]any{"parent": &parent, "field": &field, "value": &value}) &&
		object(value, map[string]any{"role": &change.Role, "vendor": &change.Vendor, "host": &change.Host, "record": &record})
	if ok && string(record) != "null" {
		change.Record = &app.ProcessorRecord{}
		ok = object(record, map[string]any{
			"name": &change.Record.Name, "terms_version": &change.Record.TermsVersion, "training": &change.Record.Training,
			"human_access": &change.Record.HumanAccess, "dpa": &change.Record.DPA, "retention": &change.Record.Retention,
		})
	}
	if !ok {
		surface.Refuse(w, http.StatusBadRequest, "bad_request")
		return
	}
	g.save(w, r, parent, app.Change{Field: field, Processor: &change})
}

// object reads a JSON object that has exactly the keys of into, each into its place: a
// string, or the raw value. A null is no string.
func object(raw json.RawMessage, into map[string]any) bool {
	var have map[string]json.RawMessage
	if json.Unmarshal(raw, &have) != nil || len(have) != len(into) {
		return false
	}
	for key, place := range into {
		value, ok := have[key]
		if !ok {
			return false
		}
		if to, isRaw := place.(*json.RawMessage); isRaw {
			*to = value
			continue
		}
		if !startsWith(value, '"') || json.Unmarshal(value, place) != nil {
			return false
		}
	}
	return true
}
