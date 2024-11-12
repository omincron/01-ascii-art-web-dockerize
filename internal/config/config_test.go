package config

import (
	"testing"
)

func TestNew(t *testing.T) {
	cfg := Conf()

	// Test default values
	if cfg.Port != ":8080" {
		t.Errorf("Expected Port to be ':8080', got '%s'", cfg.Port)
	}

	if cfg.TemplatePathLight != "templates/index.html" {
		t.Errorf("Expected TemplatePathLight to be 'templates/index.html', got '%s'", cfg.TemplatePathLight)
	}

	if cfg.TemplatePathDark != "templates/dark.html" {
		t.Errorf("Expected TemplatePathDark to be 'templates/dark.html', got '%s'", cfg.TemplatePathDark)
	}

	if cfg.BannerPath != "banners" {
		t.Errorf("Expected BannerPath to be 'banners', got '%s'", cfg.BannerPath)
	}
}
