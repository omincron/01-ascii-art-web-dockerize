package config

type Config struct {
	Port              string
	TemplatePathLight string
	TemplatePathDark  string
	BannerPath        string
}

func Conf() *Config {
	return &Config{
		Port:              ":8080",
		TemplatePathLight: "templates/index.html",
		TemplatePathDark:  "templates/dark.html",
		BannerPath:        "banners",
	}
}
