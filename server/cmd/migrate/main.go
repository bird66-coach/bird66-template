// Command migrate is the one-shot migrator: it applies the migration chain, sets up the
// database roles, rotates their passwords and the sealed values when the instance secret
// has changed, records the schema version and exits.
//
// It is the only holder of the superuser URL. It runs as its own service, before the
// instance, and exits 0, or 1 with one named line.
package main

import (
	"context"
	"errors"
	"log/slog"
	"os"
	"os/signal"
	"syscall"
	"time"

	"mentor.example/server/config"
	"mentor.example/server/storage/lifetime"
	"mentor.example/server/storage/migrate"
	"mentor.example/server/storage/roles"
	"mentor.example/server/storage/schema"
	"mentor.example/server/storage/secret"
)

func main() {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	boot := newLogger(os.Stderr, slog.LevelInfo)
	redirectStandardLog(boot)

	cfg, err := config.LoadMigrator()
	if err != nil {
		refused(boot, err)
		stop()
		os.Exit(1)
	}

	logger := newLogger(os.Stderr, levelOf(cfg.LogLevel))
	redirectStandardLog(logger)

	if err := run(ctx, cfg, logger, options{
		LockKey:  lifetime.MigratorKey,
		LockWait: 60 * time.Second,
		Schema:   migrate.Schema,
		Prefix:   roles.Prefix,
	}); err != nil {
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
	LockWait time.Duration
	Schema   string
	Prefix   string
}

// run runs the migrator once and logs what it did. A failure is one line with a fixed
// reason; the error's text is added only where it names files, checksums or the
// database's message, never a credential.
func run(ctx context.Context, cfg config.MigratorConfig, log *slog.Logger, o options) error {
	s := secret.Secrets{Current: []byte(cfg.Secret.Current)}
	if cfg.Secret.Previous != "" {
		s.Previous = []byte(cfg.Secret.Previous)
	}
	res, err := migrate.Run(ctx, migrate.Options{
		SuperuserURL: cfg.DatabaseURL,
		Schema:       o.Schema,
		Prefix:       o.Prefix,
		Secrets:      s,
		LockKey:      o.LockKey,
		LockWait:     o.LockWait,
	})
	for _, f := range res.Applied {
		log.Info("applied", "file", f)
	}
	if err != nil {
		reason := reasonOf(err)
		switch reason {
		case "changed_migration", "out_of_order", "failed":
			log.Error("migration failed", "reason", reason, "error", err.Error())
		default:
			log.Error("migration failed", "reason", reason)
		}
		return err
	}
	log.Info("roles ready", "count", res.Changed)
	log.Info("re-sealed", "count", res.Resealed)
	log.Info("sessions ended", "count", res.Ended)
	log.Info("migrated", "version", res.Version)
	return nil
}

// reasonOf maps a run's error to a fixed word.
func reasonOf(err error) string {
	switch {
	case errors.Is(err, migrate.ErrLoginRefused):
		return "login_refused"
	case errors.Is(err, migrate.ErrUnreachable):
		return "database_unreachable"
	case errors.Is(err, migrate.ErrNotSuperuser):
		return "not_superuser"
	case errors.Is(err, migrate.ErrLockHeld):
		return "lock_held"
	case errors.Is(err, migrate.ErrName):
		return "bad_name"
	case errors.Is(err, migrate.ErrSecret):
		return "bad_secret"
	case errors.Is(err, migrate.ErrSealedColumn):
		return "sealed_column"
	case errors.Is(err, migrate.ErrSealedValue):
		return "sealed_value"
	case errors.Is(err, migrate.ErrUnknownSeal):
		return "unknown_seal"
	case errors.Is(err, migrate.ErrUnknownPassword):
		return "unknown_password"
	case errors.Is(err, migrate.ErrVerifier):
		return "verifier_mismatch"
	case errors.Is(err, migrate.ErrForeignObject):
		return "foreign_object"
	case errors.Is(err, migrate.ErrSchedule):
		return "bad_schedule"
	case errors.Is(err, schema.ErrChanged):
		return "changed_migration"
	case errors.Is(err, schema.ErrOutOfOrder):
		return "out_of_order"
	}
	return "failed"
}
