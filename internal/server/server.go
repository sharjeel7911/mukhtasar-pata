package server

import (
	"log/slog"
	"net/http"
	"net/url"
	"strings"

	"github.com/sharjeel7911/mukhtasar-pata/internal/config"
	"github.com/sharjeel7911/mukhtasar-pata/internal/store"
)

// Server represents the HTTP server for the application.
type Server struct {
	store  *store.Store
	config config.Config
	host   string
	logger *slog.Logger
}

// NewServer creates a new instance of the Server struct with the provided store, configuration, and logger.
func NewServer(store *store.Store, config config.Config, logger *slog.Logger) *Server {
	config.BaseURL = strings.TrimRight(config.BaseURL, "/")
	host := ""
	if parsedURL, err := url.Parse(config.BaseURL); err == nil {
		host = parsedURL.Host
	}

	return &Server{
		store:  store,
		config: config,
		host:   host,
		logger: logger,
	}
}

// Routes sets up the HTTP routes for the server and returns an http.Handler that can be used to serve requests.
func (s *Server) Routes() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /healthz", s.handleHealth)
	mux.HandleFunc("POST /api/links", s.apiCreate)
	mux.HandleFunc("GET /api/links", s.apiList)
	mux.HandleFunc("GET /api/links/{code}", s.apiGet)
	mux.HandleFunc("DELETE /api/links/{code}", s.apiDelete)
	return mux
}
