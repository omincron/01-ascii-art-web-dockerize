package service

import (
	"ascii-art-web/internal/config"
	"os"
	"path/filepath"
	"reflect"
	"testing"
)

func setupTestService() *AsciiService {
	cfg := &config.Config{
		BannerPath: "../../banners",
	}
	return New(cfg)
}

func TestNew(t *testing.T) {
	cfg := &config.Config{BannerPath: "test/path"}
	service := New(cfg)

	if service.cfg != cfg {
		t.Errorf("New() did not set config correctly")
	}

	expectedBanners := map[string]bool{
		"shadow":     true,
		"standard":   true,
		"thinkertoy": true,
	}

	if !reflect.DeepEqual(service.validBanners, expectedBanners) {
		t.Errorf("New() did not set validBanners correctly")
	}
}

func TestDecToLine(t *testing.T) {
	service := setupTestService()

	testCases := []struct {
		input    int
		expected int
	}{
		{32, 0},
		{65, 297},
		{126, 846},
		{31, 0},
		{127, 0},
	}

	for _, tc := range testCases {
		result := service.DecToLine(tc.input)
		if result != tc.expected {
			t.Errorf("DecToLine(%d) = %d; want %d", tc.input, result, tc.expected)
		}
	}
}

func TestPrintLinesFromIndices(t *testing.T) {
	service := setupTestService()
	lines := []string{"line1", "line2", "line3"}

	testCases := []struct {
		index    int
		expected string
	}{
		{0, "line1"},
		{1, "line2"},
		{2, "line3"},
		{-1, ""},
		{3, ""},
	}

	for _, tc := range testCases {
		result := service.PrintLinesFromIndices(lines, tc.index)
		if result != tc.expected {
			t.Errorf("PrintLinesFromIndices(lines, %d) = %s; want %s", tc.index, result, tc.expected)
		}
	}
}

func TestGenerateASCIIArt(t *testing.T) {
	service := setupTestService()

	testCases := []struct {
		input       string
		banner      string
		expectError bool
	}{
		{"Hello", "standard", false},
		{"World", "shadow", false},
		{"Test", "thinkertoy", false},
		{"Invalid", "nonexistent", true},
	}

	for _, tc := range testCases {
		result, err := service.GenerateASCIIArt(tc.input, tc.banner)
		if tc.expectError {
			if err == nil {
				t.Errorf("GenerateASCIIArt(%s, %s) expected an error, but got none", tc.input, tc.banner)
			}
		} else {
			if err != nil {
				t.Errorf("GenerateASCIIArt(%s, %s) returned unexpected error: %v", tc.input, tc.banner, err)
			}
			if result == "" {
				t.Errorf("GenerateASCIIArt(%s, %s) returned empty result", tc.input, tc.banner)
			}
		}
	}
}

func TestGetAvailableBanners(t *testing.T) {
	// Create a temporary directory for test banner files
	tempDir, err := os.MkdirTemp("", "test_banners")
	if err != nil {
		t.Fatalf("Failed to create temp directory: %v", err)
	}
	defer os.RemoveAll(tempDir)

	// Create some test banner files
	testBanners := []string{"banner1.txt", "banner2.txt", "not_a_banner.png"}
	for _, banner := range testBanners {
		_, err := os.Create(filepath.Join(tempDir, banner))
		if err != nil {
			t.Fatalf("Failed to create test banner file: %v", err)
		}
	}

	// Create a service with the test directory
	cfg := &config.Config{BannerPath: tempDir}
	service := New(cfg)

	banners, err := service.GetAvailableBanners()
	if err != nil {
		t.Fatalf("GetAvailableBanners() returned unexpected error: %v", err)
	}

	expectedBanners := []string{"banner1", "banner2"}
	if !reflect.DeepEqual(banners, expectedBanners) {
		t.Errorf("GetAvailableBanners() = %v; want %v", banners, expectedBanners)
	}

	// Test with an empty directory
	emptyDir, _ := os.MkdirTemp("", "empty_banners")
	defer os.RemoveAll(emptyDir)

	cfg.BannerPath = emptyDir
	service = New(cfg)

	_, err = service.GetAvailableBanners()
	if err == nil {
		t.Errorf("GetAvailableBanners() expected an error for empty directory, but got none")
	}
}
