package app

import (
	"context"

	"mentor.example/server/core"
)

// Persona is what the Persona and voice tab shows: the head draft's three texts, and the most
// characters each may hold. RevisionID is empty while nothing is stored, and the texts are
// empty while no persona is.
type Persona struct {
	RevisionID string
	PersonaTexts
	Limits PersonaLimits
}

// PersonaTexts is a persona, a manner and the reason for them.
type PersonaTexts struct{ Persona, Manner, Rationale string }

// PersonaLimits is the most characters each of the three texts may hold.
type PersonaLimits struct{ Persona, Manner, Rationale int }

// Persona reads the head draft's persona.
func (w *Writer) Persona(ctx context.Context) (Persona, error) {
	head, v, err := w.head(ctx)
	if err != nil {
		return Persona{}, err
	}
	return Persona{
		RevisionID: head.RevisionID, PersonaTexts: PersonaTexts(v.persona),
		Limits: PersonaLimits{Persona: core.MaxPersona, Manner: core.MaxManner, Rationale: core.MaxRationale},
	}, nil
}
