//go:build !egressplant

package main

import (
	"context"
	"net/http"
)

// plants returns the hooks a release carries: each does nothing, and Request returns the
// handler it is given, so the release's chain is the handler itself. plant_egress.go, built
// only by the deploy check, returns three that each make one outbound call.
func plants() plantHooks {
	return plantHooks{
		Start:   func(context.Context) {},
		Request: func(next http.Handler) http.Handler { return next },
		Tick:    func(context.Context) {},
	}
}
