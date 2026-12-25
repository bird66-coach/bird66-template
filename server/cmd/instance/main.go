// Command instance is the composition root: it reads the configuration, builds the
// adapters, loads and verifies the supplier pack, builds one database pool per serving role
// and the lifetime connection, and serves the probes.
//
// It is the only place that builds adapters and stores. Every other package receives the
// values it needs from here, never the configuration package.
package main

import (
	"context"
	"errors"
	"log/slog"
	"net"
	"net/http"
	"os"
	"os/signal"
	"sync/atomic"
	"syscall"
	"time"

	"mentor.example/server/adapters/pack"
	"mentor.example/server/app"
	"mentor.example/server/config"
	"mentor.example/server/core"
	"mentor.example/server/storage/console"
	"mentor.example/server/storage/lifetime"
	"mentor.example/server/storage/roles"
	"mentor.example/server/storage/secret"
)

func main() {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	boot := newLogger(os.Stderr, slog.LevelInfo)
	redirectStandardLog(boot)

	cfg, err := config.Load()
	if err != nil {
		refused(boot, err)
		stop()
		os.Exit(1)
	}

	logger := newLogger(os.Stderr, levelOf(cfg.LogLevel))
	redirectStandardLog(logger)

	ln, err := net.Listen("tcp", cfg.Addr)
	if err != nil {
		logger.Error("listen failed", "error", err)
		stop()
		os.Exit(1)
	}
	if err := run(ctx, cfg, logger, ln, options{LockKey: lifetime.InstanceKey, Prefix: roles.Prefix, Retry: 5 * time.Second, Shutdown: 10 * time.Second, Append: 10 * time.Second, pack: embeddedPack(), identity: buildIdentity}); err != nil {
		stop()
		os.Exit(1)
	}
}

// refused writes the one line a refused configuration gets. The error names the variable
// and never its value.
func refused(log *slog.Logger, err error) {
	log.Error("configuration refused", "error", err)
}

// options are what the tests vary.
type options struct {
	LockKey  int64
	Prefix   string
	Retry    time.Duration
	Shutdown time.Duration
	Append   time.Duration // bounds the pack_loaded append
	step     func(string)
	looped   func() // a test's own: called when the publishing loop has returned
	pack     packLoader
	identity string                            // the build identity as the linker set it: empty, or 64 characters
	gitHub   string                            // GitHub's API address; empty is GitHub's own
	fuller   func(vendor, model string) string // the list of models' own when nil
}

// packLoader loads and verifies the supplier pack. It is the pack seam's method set; cmd
// may not import ports, so it names its own.
type packLoader interface {
	Load() (core.Pack, error)
}

// embeddedPack is the pack the binary carries, verified against the compiled keys.
func embeddedPack() packLoader {
	return pack.Loader{FS: pack.Embedded(), Keys: pack.SupplierKeys}
}

// packState is the pack this process loaded, or why it was refused, and whether its
// pack_loaded event is written. The console's overview and its write path read it.
type packState struct {
	pack    core.Pack
	err     error
	written atomic.Bool
}

// loadPack loads the pack and makes this process's state of it. Whatever is compiled when
// the pack loads is compiled in here, so that a test which calls it holds what run holds.
//
// A refused pack is not a configuration error: the instance runs and reports not ready. The
// log carries only the reason word; packsign verify gives a refusal's detail.
func loadPack(loader packLoader, log *slog.Logger) *packState {
	ps := &packState{}
	ps.pack, ps.err = loader.Load()
	if ps.err != nil {
		log.Error("pack refused", "reason", reasonOf(ps.err))
	} else {
		log.Info("pack loaded", "version", ps.pack.Version, "pack_hash", ps.pack.Hash, "draft", ps.pack.Draft)
	}
	return ps
}

// lexicon is the lists compiled from the loaded pack, which every save is checked with, or
// nil while this process holds none: a save is then refused. No list is compiled when the
// pack loads until Story 3.1's Group S, so it is nil for every pack, and at Group S it
// returns what loadPack compiled.
func (ps *packState) lexicon() *core.CompiledLexicon { return nil }

// verified is the pack the loader verified, or nil where it refused one. The write path asks
// it about every overlay, and records its version and hash.
func (ps *packState) verified() *core.Pack {
	if ps.err != nil {
		return nil
	}
	return &ps.pack
}

// plantHooks are three points where a build can add an outbound call: at start, on every
// request, and on the maintenance loop's tick. A release's hooks do nothing (plant.go); the
// deploy check's planted build makes one call at each (plant_egress.go).
type plantHooks struct {
	Start   func(context.Context)
	Request func(http.Handler) http.Handler
	Tick    func(context.Context)
}

// errStopping is readiness once the process has been told to stop.
var errStopping = errors.New("instance: stopping")

// errPackUnrecorded is readiness while the pack loaded but its event is not yet written.
var errPackUnrecorded = errors.New("instance: the pack_loaded event is not yet written")

// run serves until ctx ends or serving fails, then stops in order: readiness answers not
// ready, the maintenance loop and the publishing loop stop and a publish in hand is ended,
// the server stops serving, the sign-in codes asked for go out, and the lock is released. So
// a waiting copy can take the lock only after this one has stopped serving. A server that
// has not drained within the shutdown bound has its remaining connections closed before
// the lock goes, and a code that has not gone by then is not sent.
func run(ctx context.Context, cfg config.Config, log *slog.Logger, ln net.Listener, opts options) error {
	step := func(name string) {
		if opts.step != nil {
			opts.step(name)
		}
	}

	// Empty is a plain build. A malformed one is a broken image, and stops the start: read as
	// none, it would surface only as a publish that never passes.
	identity, err := checkedIdentity(opts.identity)
	if err != nil {
		ln.Close()
		log.Error("build identity refused")
		return err
	}

	served := &app.Served{}
	built, err := wire(cfg, served)
	if err != nil {
		ln.Close()
		log.Error("adapters refused", "error", err)
		return err
	}

	// No loader is a wiring mistake, never a default: a caller that forgot one would
	// otherwise run on the tree's pack and the compiled keys without saying so.
	if opts.pack == nil {
		panic("instance: run was given no pack loader")
	}
	ps := loadPack(opts.pack, log)

	secrets := secret.Secrets{Current: []byte(cfg.Secret.Current)}
	if cfg.Secret.Previous != "" {
		secrets.Previous = []byte(cfg.Secret.Previous)
	}
	pools, err := roles.Open(cfg.DatabaseURL, opts.Prefix, secrets)
	if err != nil {
		// No error text is logged: a connection string's error can quote it.
		ln.Close()
		log.Error("database configuration refused")
		return err
	}
	holder := lifetime.Open(pools.DB(roles.Console), opts.LockKey)
	store := console.New(pools.DB(roles.Console))

	var stopping atomic.Bool
	ready := func() error {
		if stopping.Load() {
			return errStopping
		}
		if err := holder.Ready(); err != nil {
			return err
		}
		if ps.err != nil {
			return ps.err
		}
		if !ps.written.Load() {
			return errPackUnrecorded
		}
		return nil
	}
	// record writes the pack_loaded event once the database is ready, and tries again on
	// the next pass if the append fails. The append is bounded: it runs in the maintenance
	// loop, under a context the stop does not cancel, so a connection that stopped
	// answering would otherwise hold up the lock's upkeep and the ordered stop. A failure
	// is logged when it first happens and when its cause changes, not on every pass.
	lastFailure := ""
	record := func(ctx context.Context) {
		if ps.err != nil || ps.written.Load() || holder.Ready() != nil {
			return
		}
		bounded, cancel := context.WithTimeout(ctx, opts.Append)
		defer cancel()
		if err := store.PackLoaded(bounded, ps.pack.Version, ps.pack.Hash); err != nil {
			if err.Error() != lastFailure {
				log.Warn("pack event failed", "error", err)
				lastFailure = err.Error()
			}
			return
		}
		ps.written.Store(true)
	}

	refuse := func(err error) error {
		ln.Close()
		_ = holder.Close()
		_ = pools.Close()
		log.Error("adapters refused", "error", err)
		return err
	}
	relay, err := newRelay(cfg)
	if err != nil {
		return refuse(err)
	}
	door, err := newDoor(cfg, pools, relay.Send)
	if err != nil {
		return refuse(err)
	}
	// The loops stop when run stops, whichever ended it: the signal, or serving failing.
	loop, stopLoop := context.WithCancel(ctx)
	defer stopLoop()

	pub := newPublishing(loop, ready, cfg, opts.gitHub, store, ps, served, ps.lexicon, identity, time.Now, log)
	if opts.fuller != nil {
		pub.publisher.Fuller = opts.fuller
	}
	// With no relay there is no app either, and Send is then never called.
	members, err := newMembers(cfg, pools, secrets, relay.Send, served, ready, time.Now, log)
	if err != nil {
		return refuse(err)
	}
	var follow func(context.Context)
	if members != nil {
		follow = members.follow
	}
	root := routes(cfg, door, members, store, ps, ps.lexicon, pub, built.voice != nil, ready, time.Now, log)
	hooks := plants()
	srv := newServer(hooks.Request(root), log)

	log.Info("starting",
		"addr", ln.Addr().String(),
		"vendor", cfg.Model.Vendor,
		"voice", built.voice != nil,
		"hosts", cfg.AllowList,
		"build_identity", identity)

	maintained := make(chan struct{})
	go func() {
		defer close(maintained)
		maintain(loop, holder, ready, func(c context.Context) { record(c); hooks.Tick(loop) }, pools.UsingPrevious, opts.Retry, log)
	}()

	published := make(chan struct{})
	go func() {
		defer close(published)
		publishLoop(loop, pub.publisher, ready, opts.Retry, follow)
		if opts.looped != nil {
			opts.looped()
		}
	}()

	serving := make(chan error, 1)
	go func() { serving <- srv.Serve(ln) }()
	hooks.Start(ctx)

	var stopErr error
	select {
	case <-ctx.Done():
	case err := <-serving:
		stopErr = err
		log.Error("serving failed", "error", err)
	}

	stopping.Store(true)
	log.Info("not ready", "reason", "stopping")
	step("not_ready")

	stopLoop()
	<-maintained
	step("maintenance_stopped")
	<-published
	step("publishing_stopped")

	shutdownCtx, cancel := context.WithTimeout(context.Background(), opts.Shutdown)
	defer cancel()
	if err := srv.Shutdown(shutdownCtx); err != nil {
		log.Error("shutdown timed out", "error", err)
		_ = srv.Close()
		if stopErr == nil {
			stopErr = err
		}
	}
	step("served")

	// After the server, so that no request asks for another, and before the pools: the codes
	// asked for already go out.
	if members != nil {
		members.Close(shutdownCtx)
	}

	_ = holder.Close()
	_ = pools.Close()
	step("closed")

	log.Info("stopped")
	return stopErr
}

// maintain calls Maintain at once and then every retry, then after, then reads ready and
// logs one line when readiness changes, and one when the database logins start or stop
// using the previous secret, so the operator knows when it can be removed. Reading ready
// after the step that writes the pack's event keeps a good start from logging a passing
// pack_unrecorded.
//
// Each Maintain runs under a context the stop signal does not cancel, and the stop is
// checked only between calls: pgx closes a connection whose context ends mid-read, which
// would release the lock while this copy is still serving. Stopping waits for at most one
// Maintain, and a Maintain that ends after the stop logs nothing: run has already said the
// copy is stopping.
func maintain(ctx context.Context, holder *lifetime.Holder, ready func() error, after func(context.Context), usingPrevious func() bool, retry time.Duration, log *slog.Logger) {
	ticker := time.NewTicker(retry)
	defer ticker.Stop()
	steps := context.WithoutCancel(ctx)
	var last error
	first := true
	previous := false
	for {
		holder.Maintain(steps)
		if ctx.Err() != nil {
			return
		}
		after(steps)
		now := ready()
		if first || now != last {
			if now == nil {
				log.Info("ready")
			} else {
				log.Info("not ready", "reason", reasonOf(now))
			}
			first, last = false, now
		}
		if p := usingPrevious(); p != previous {
			if p {
				log.Info("previous secret in use")
			} else {
				log.Info("previous secret no longer in use")
			}
			previous = p
		}
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
		}
	}
}

// reasonOf maps a readiness error to a fixed word.
func reasonOf(err error) string {
	switch {
	case errors.Is(err, lifetime.ErrDatabaseUnreachable):
		return "database_unreachable"
	case errors.Is(err, lifetime.ErrLoginRefused):
		return "login_refused"
	case errors.Is(err, lifetime.ErrLockHeldElsewhere):
		return "lock_held_elsewhere"
	case errors.Is(err, lifetime.ErrConnectionLost):
		return "connection_lost"
	case errors.Is(err, lifetime.ErrSchemaBehind):
		return "schema_behind"
	case errors.Is(err, lifetime.ErrClosed), errors.Is(err, errStopping):
		return "stopping"
	case errors.Is(err, pack.ErrUnsigned):
		return "pack_unsigned"
	case errors.Is(err, pack.ErrUnknownKey):
		return "pack_unknown_key"
	case errors.Is(err, pack.ErrRetiredKey):
		return "pack_retired_key"
	case errors.Is(err, pack.ErrAltered):
		return "pack_altered"
	case errors.Is(err, pack.ErrUnknownSchema):
		return "pack_unknown_schema"
	case errors.Is(err, pack.ErrMalformed):
		return "pack_malformed"
	case errors.Is(err, pack.ErrExtraFile):
		return "pack_extra_file"
	case errors.Is(err, pack.ErrMissingFile):
		return "pack_missing_file"
	case errors.Is(err, errPackUnrecorded):
		return "pack_unrecorded"
	}
	return "starting"
}
