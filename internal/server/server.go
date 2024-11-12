package server

import (
	"ascii-art-web/internal/config"
	"ascii-art-web/internal/handlers"
	"net/http"
)

type Server struct {
	server *http.Server
}

func Create(cfg *config.Config) *Server {
	mux := http.NewServeMux()
	h := handlers.Themechange(cfg)

	// Register handlers
	mux.HandleFunc("/", h.Home)
	mux.HandleFunc("/generate", h.Generate)
	mux.HandleFunc("/dark", h.DarkMode)
	// mux.HandleFunc("/export", h.Export)

	return &Server{
		server: &http.Server{
			Addr:    cfg.Port,
			Handler: mux,
		},
	}
}

func (s *Server) Start() error {
	return s.server.ListenAndServe()
}
