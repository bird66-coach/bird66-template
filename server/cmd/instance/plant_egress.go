//go:build egressplant

package main

import (
	"context"
	"net"
	"net/http"
	"time"
)

// plants returns three planted outbound calls, one at start, one per request and one on
// the maintenance loop's tick, each to a host of its own. Only the deploy check builds this
// file, to show its egress check turns red on each. Each call is bounded at two seconds,
// logs nothing and ignores its result. The start hook also dials a bare address, one the
// check's network has no route to (TEST-NET-3), so the check's no-route count is shown to
// catch a call that looks up no name.
func plants() plantHooks {
	return plantHooks{
		Start: func(ctx context.Context) {
			dialPlant(ctx, "start.plant.supplier.test:443")
			dialPlant(ctx, "203.0.113.9:443")
		},
		Request: func(next http.Handler) http.Handler {
			return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				dialPlant(r.Context(), "request.plant.supplier.test:443")
				next.ServeHTTP(w, r)
			})
		},
		Tick: func(ctx context.Context) { dialPlant(ctx, "schedule.plant.supplier.test:443") },
	}
}

func dialPlant(ctx context.Context, addr string) {
	bounded, cancel := context.WithTimeout(ctx, 2*time.Second)
	defer cancel()
	var d net.Dialer
	if conn, err := d.DialContext(bounded, "tcp", addr); err == nil {
		_ = conn.Close()
	}
}
