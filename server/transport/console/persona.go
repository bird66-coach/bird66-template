package console

import (
	"encoding/json"
	"net/http"

	"mentor.example/server/app"
	"mentor.example/server/transport/surface"
)

// personaBody is the Persona and voice tab's read.
type personaBody struct {
	RevisionID string            `json:"revision_id"`
	Persona    string            `json:"persona"`
	Manner     string            `json:"manner"`
	Rationale  string            `json:"rationale"`
	Limits     personaLimitsBody `json:"limits"`
}

type personaLimitsBody struct {
	Persona   int `json:"persona"`
	Manner    int `json:"manner"`
	Rationale int `json:"rationale"`
}

func (g *group) persona(w http.ResponseWriter, r *http.Request) {
	p, err := g.Write.Persona(r.Context())
	if err != nil {
		surface.Refuse(w, http.StatusServiceUnavailable, "store_unavailable")
		return
	}
	surface.Reply(w, personaBody{
		RevisionID: p.RevisionID, Persona: p.Persona, Manner: p.Manner, Rationale: p.Rationale,
		Limits: personaLimitsBody(p.Limits),
	})
}

// savePersona saves the persona, the manner and the reason together. Each must be a string:
// one left out would otherwise withdraw what the operator wrote.
func (g *group) savePersona(w http.ResponseWriter, r *http.Request) {
	var body struct {
		Parent    string          `json:"parent"`
		Persona   json.RawMessage `json:"persona"`
		Manner    json.RawMessage `json:"manner"`
		Rationale json.RawMessage `json:"rationale"`
	}
	ok := surface.Decode(r, &body)
	var p app.PersonaTexts
	for _, text := range []struct {
		raw  json.RawMessage
		into *string
	}{{body.Persona, &p.Persona}, {body.Manner, &p.Manner}, {body.Rationale, &p.Rationale}} {
		ok = ok && startsWith(text.raw, '"') && json.Unmarshal(text.raw, text.into) == nil
	}
	if !ok {
		surface.Refuse(w, http.StatusBadRequest, "bad_request")
		return
	}
	g.save(w, r, body.Parent, app.Change{Field: "persona", Persona: &p})
}
