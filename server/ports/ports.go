// Package ports declares the three seams a vendor plugs into: the model, the voice and
// the pack loader. Each signature uses only core's types.
package ports

import (
	"context"

	"mentor.example/server/core"
)

// Model is the model seam.
type Model interface {
	// Stream makes one call. It hands each piece of the reply to emit as it arrives, once
	// the model that answers is known to be the one that was asked for, and returns the whole
	// reply when the vendor says it has ended. The pieces joined are the response's Text,
	// byte for byte, unless Stop is StopRefused: Text is then empty whatever was handed over,
	// and the caller drops what it has. A nil emit is a caller that wants the return alone.
	//
	// An error from emit ends the call and is returned as it is. Beside any error the
	// response has no Text and no Stop, and what was handed over is not a reply. If the
	// vendor had begun to answer, the response still names the model that answered, the usage
	// and the cost so far, which is a floor: the vendor counts the output at the end.
	Stream(ctx context.Context, req core.ModelRequest, emit func(core.ModelChunk) error) (core.ModelResponse, error)

	// Capabilities is what one model takes, by its identifier: none for a model the
	// implementation does not know.
	Capabilities(model string) core.ModelCapabilities
}

// Voice is the voice seam: one interface with a speak and a listen capability set.
type Voice interface {
	Speak(ctx context.Context, sentence string) ([]byte, error)
	Capabilities() core.VoiceCapabilities
}

// PackLoader is the pack seam.
type PackLoader interface {
	Load() (core.Pack, error)
}
