package handlers

import (
	"ascii-art-web/internal/config"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func setupTestHandler() *Handler {
	cfg := &config.Config{
		TemplatePathLight: "../../templates/index.html",
		TemplatePathDark:  "../../templates/dark.html",
		BannerPath:        "../../banners",
	}
	return Themechange(cfg)
}

func TestHome(t *testing.T) {
	h := setupTestHandler()

	tests := []struct {
		name           string
		method         string
		path           string
		expectedStatus int
	}{
		{"Valid GET request", http.MethodGet, "/", http.StatusOK},
		{"Invalid method", http.MethodPost, "/", http.StatusMethodNotAllowed},
		{"Invalid path", http.MethodGet, "/invalid", http.StatusNotFound},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			req, err := http.NewRequest(tt.method, tt.path, nil)
			if err != nil {
				t.Fatal(err)
			}

			rr := httptest.NewRecorder()
			handler := http.HandlerFunc(h.Home)
			handler.ServeHTTP(rr, req)

			if status := rr.Code; status != tt.expectedStatus {
				t.Errorf("handler returned wrong status code: got %v want %v",
					status, tt.expectedStatus)
			}
		})
	}
}

func TestGenerate(t *testing.T) {
	h := setupTestHandler()

	tests := []struct {
		name           string
		method         string
		inputText      string
		banner         string
		theme          string
		expectedStatus int
	}{
		{"Valid POST request", http.MethodPost, "Hello", "standard", "light", http.StatusSeeOther},
		{"Invalid method", http.MethodGet, "Hello", "standard", "light", http.StatusSeeOther},
		{"Empty input", http.MethodPost, "", "standard", "light", http.StatusBadRequest},
		{"Invalid input", http.MethodPost, "Hello世界", "standard", "light", http.StatusBadRequest},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			form := strings.NewReader(
				"inputText=" + tt.inputText +
					"&banner=" + tt.banner +
					"&theme=" + tt.theme)
			req, err := http.NewRequest(tt.method, "/generate", form)
			if err != nil {
				t.Fatal(err)
			}
			req.Header.Set("Content-Type", "application/x-www-form-urlencoded")

			rr := httptest.NewRecorder()
			handler := http.HandlerFunc(h.Generate)
			handler.ServeHTTP(rr, req)

			if status := rr.Code; status != tt.expectedStatus {
				t.Errorf("handler returned wrong status code: got %v want %v",
					status, tt.expectedStatus)
			}
		})
	}
}

func TestDarkMode(t *testing.T) {
	h := setupTestHandler()

	tests := []struct {
		name           string
		method         string
		expectedStatus int
	}{
		{"Valid GET request", http.MethodGet, http.StatusOK},
		{"Invalid method", http.MethodPost, http.StatusMethodNotAllowed},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			req, err := http.NewRequest(tt.method, "/dark", nil)
			if err != nil {
				t.Fatal(err)
			}

			rr := httptest.NewRecorder()
			handler := http.HandlerFunc(h.DarkMode)
			handler.ServeHTTP(rr, req)

			if status := rr.Code; status != tt.expectedStatus {
				t.Errorf("handler returned wrong status code: got %v want %v",
					status, tt.expectedStatus)
			}
		})
	}
}
