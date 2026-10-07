package main

import (
	"log"
	"log/slog"
	"net/http"
	"time"

	"mentor.example/server/adapters/model"
	"mentor.example/server/adapters/voice"
	"mentor.example/server/config"
	"mentor.example/server/transport"
)

// built holds the adapters. Nothing uses them until the session path exists.
type built struct {
	model *model.Adapter
	voice *voice.Client
}

// wire builds the adapters from configuration values: the model adapter always, and the
// voice adapter when a voice service is configured.
func wire(cfg config.Config) (built, error) {
	var b built
	m, err := model.New(model.Config{
		Vendor:       cfg.Model.Vendor,
		Endpoint:     cfg.Model.BaseURL(),
		APIKey:       cfg.Model.APIKey,
		DefaultModel: cfg.Model.CoachModel,
	})
	if err != nil {
		return built{}, err
	}
	b.model = m
	if cfg.Voice.Endpoint != "" {
		v, err := voice.New(voice.Config{
			Endpoint: cfg.Voice.Endpoint,
			Voice:    cfg.Voice.Voice,
			Timeout:  time.Duration(cfg.Voice.TimeoutSeconds) * time.Second,
		})
		if err != nil {
			return built{}, err
		}
		b.voice = v
	}
	return b, nil
}

// newServer is the HTTP server run serves on: the access log around the handler, a bound
// on reading a request's header, and the server's own error log through the stderr writer.
func newServer(h http.Handler, logger *slog.Logger) *http.Server {
	return &http.Server{
		Handler:           transport.AccessLog(h, logger),
		ReadHeaderTimeout: 10 * time.Second,
		ErrorLog:          log.New(logWriter{logger}, "", 0),
	}
}
