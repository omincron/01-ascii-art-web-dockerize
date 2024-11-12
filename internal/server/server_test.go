package server

import (
	"ascii-art-web/internal/config"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestCreate(t *testing.T) {
	cfg := &config.Config{
		Port:              ":8080",
		TemplatePathLight: "../../templates/index.html",
		TemplatePathDark:  "../../templates/dark.html",
		BannerPath:        "../../banners",
	}

	s := Create(cfg)

	if s == nil {
		t.Fatal("Create returned nil")
	}

	if s.server == nil {
		t.Fatal("server is nil")
	}

	if s.server.Addr != cfg.Port {
		t.Errorf("Expected server address %s, got %s", cfg.Port, s.server.Addr)
	}
}

func TestHandlerRegistration(t *testing.T) {
	cfg := &config.Config{
		Port:              ":8080",
		TemplatePathLight: "../../templates/index.html",
		TemplatePathDark:  "../../templates/dark.html",
		BannerPath:        "../../banners",
	}

	s := Create(cfg)

	testCases := []struct {
		name string
		path string
	}{
		{"Home", "/"},
		{"Generate", "/generate"},
		{"Dark Mode", "/dark"},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			req, err := http.NewRequest("GET", tc.path, nil)
			if err != nil {
				t.Fatal(err)
			}

			rr := httptest.NewRecorder()
			s.server.Handler.ServeHTTP(rr, req)

			if rr.Code == http.StatusNotFound {
				t.Errorf("Handler for %s is not registered", tc.path)
			}
		})
	}
}
