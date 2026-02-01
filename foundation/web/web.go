// Package web provides HTTP router registration, middleware, and graceful shutdown.
package web

import (
	"context"
	"errors"
	"net/http"
	"time"

	"rbac/foundation/logger"
)

// App holds the HTTP server and router for the application.
type App struct {
	mux     *http.ServeMux
	server  *http.Server
	log     logger.Interface
	timeout time.Duration
}

// Config configures the web App.
type Config struct {
	Host         string
	Port         string
	ReadTimeout  time.Duration
	WriteTimeout time.Duration
	IdleTimeout  time.Duration
}

// New creates a new web App with middleware applied.
func New(cfg Config, log logger.Interface) *App {
	if log == nil {
		log = logger.New(nil)
	}
	mux := http.NewServeMux()
	timeout := 30 * time.Second
	if cfg.ReadTimeout > 0 {
		timeout = cfg.ReadTimeout
	}
	app := &App{
		mux:     mux,
		log:     log,
		timeout: timeout,
	}
	app.server = &http.Server{
		Addr:         cfg.Host + ":" + cfg.Port,
		Handler:      app.chain(mux),
		ReadTimeout:  cfg.ReadTimeout,
		WriteTimeout: cfg.WriteTimeout,
		IdleTimeout:  cfg.IdleTimeout,
	}
	return app
}

// chain wraps the handler with logging, panic recovery, and request ID.
func (a *App) chain(h http.Handler) http.Handler {
	return recovery(a.log, requestID(logRequest(a.log, h)))
}

// HandleFunc registers the handler for the given pattern.
func (a *App) HandleFunc(pattern string, handler func(http.ResponseWriter, *http.Request)) {
	a.mux.HandleFunc(pattern, handler)
}

// Handle registers the handler for the given pattern.
func (a *App) Handle(pattern string, handler http.Handler) {
	a.mux.Handle(pattern, handler)
}

// ServeHTTP implements http.Handler so App can be used as the root handler.
func (a *App) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	a.mux.ServeHTTP(w, r)
}

// Start starts the HTTP server. It blocks until the server is shut down.
func (a *App) Start() error {
	a.log.Info("web server listening", "addr", a.server.Addr)
	if err := a.server.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
		return err
	}
	return nil
}

// Shutdown gracefully shuts down the server with the given timeout.
func (a *App) Shutdown(ctx context.Context) error {
	return a.server.Shutdown(ctx)
}
