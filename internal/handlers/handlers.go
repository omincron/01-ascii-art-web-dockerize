package handlers

import (
	"ascii-art-web/internal/config"
	"ascii-art-web/internal/service"
	"html/template"
	"net/http"
	"regexp"
)

type Handler struct {
	cfg          *config.Config
	service      *service.AsciiService
	templates    map[string]*template.Template
	asciiArtTemp string // Store temporary ASCII art result
}

func Themechange(cfg *config.Config) *Handler {
	return &Handler{
		cfg:     cfg,
		service: service.New(cfg),
		templates: map[string]*template.Template{
			"light": template.Must(template.ParseFiles(cfg.TemplatePathLight)),
			"dark":  template.Must(template.ParseFiles(cfg.TemplatePathDark)),
		},
	}
}

// Home handles the main page
func (h *Handler) Home(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	if r.URL.Path != "/" {
		http.NotFound(w, r)
		return
	}

	banners, err := h.service.GetAvailableBanners()
	if err != nil {
		http.Error(w, "Failed to load banners", http.StatusInternalServerError)
		return
	}

	data := struct {
		Art     string
		Banners []string
		Theme   string
	}{
		Art:     h.asciiArtTemp,
		Banners: banners,
		Theme:   "light",
	}

	h.asciiArtTemp = "" // Clear temporary storage
	if err := h.templates["light"].ExecuteTemplate(w, "index.html", data); err != nil {
		http.Error(w, "Failed to render template", http.StatusInternalServerError)
		return
	}
}

// Generate handles ASCII art generation
func (h *Handler) Generate(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Redirect(w, r, "/", http.StatusSeeOther)
		return
	}

	input := r.FormValue("inputText")
	banner := r.FormValue("banner")
	theme := r.FormValue("theme")

	if input == "" {
		http.Error(w, "Text input is required", http.StatusBadRequest)
		return
	}

	// Regular expression to allow Latin characters, numbers, and special characters
	latinRegex := regexp.MustCompile(`^[A-Za-z0-9\s.,!?@#\$%\^&\*\(\)\-\+=\[\]\{\}\<\>\"\\/\~\|]+$`)
	if !latinRegex.MatchString(input) {
		http.Error(w, "Error 400: Only Latin characters, numbers and allowed special characters are permitted", http.StatusBadRequest)
		return
	}

	asciiArt, err := h.service.GenerateASCIIArt(input, banner)
	if err != nil {
		http.Error(w, "Error 500: Failed to generate ASCII art", http.StatusInternalServerError)
		return
	}

	h.asciiArtTemp = asciiArt
	if theme == "dark" {
		http.Redirect(w, r, "/dark", http.StatusSeeOther)
	} else {
		http.Redirect(w, r, "/", http.StatusSeeOther)
	}
}

// DarkMode handles the dark theme version of the page
func (h *Handler) DarkMode(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "Error 405: Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	banners, err := h.service.GetAvailableBanners()
	if err != nil {
		http.Error(w, "Error 500: Failed to load banners", http.StatusInternalServerError)
		return
	}

	data := struct {
		Art     string
		Banners []string
		Theme   string
	}{
		Art:     h.asciiArtTemp,
		Banners: banners,
		Theme:   "dark",
	}

	h.asciiArtTemp = "" // Clear temporary storage
	if err := h.templates["dark"].ExecuteTemplate(w, "dark.html", data); err != nil {
		http.Error(w, "Failed to render template", http.StatusInternalServerError)
		return
	}
}

// Export handles downloading the ASCII art
// func (h *Handler) Export(w http.ResponseWriter, r *http.Request) {
// 	if r.Method != http.MethodPost {
// 		http.Error(w, "Error 405: Method not allowed", http.StatusMethodNotAllowed)
// 		return
// 	}

// 	art := r.FormValue("art")
// 	format := r.FormValue("format")

// 	if art == "" {
// 		http.Error(w, "No content to export", http.StatusBadRequest)
// 		return
// 	}

// 	var contentType, filename string
// 	switch format {
// 	case "txt":
// 		contentType = "text/plain"
// 		filename = "ascii-art.txt"
// 	case "doc":
// 		contentType = "application/msword"
// 		filename = "ascii-art.doc"
// 	default:
// 		http.Error(w, "Invalid format", http.StatusBadRequest)
// 		return
// 	}

// 	w.Header().Set("Content-Type", contentType)
// 	w.Header().Set("Content-Disposition", fmt.Sprintf("attachment; filename=%s", filename))
// 	w.Write([]byte(art))
// }
