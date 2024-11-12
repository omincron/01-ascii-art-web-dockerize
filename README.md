ASCII Art Web Generator
Overview

The ASCII Art Web Generator is a web application built using Go that allows users to create and download ASCII art from custom text input. Users can choose from various banner styles and toggle between light and dark themes for an improved user experience.
Features

    Generate ASCII art with customizable text and banner styles.
    Choose between light and dark themes for display.
    Export generated ASCII art as .txt or .doc files.
    Input validation to ensure only supported characters are used.

Project Structure

ascii-art-web/
│
├── internal/
│   ├── config/              # Configuration management
│   ├── handlers/            # HTTP request handlers
│   ├── models/              # Data models for the application
│   └── service/             # Core logic for ASCII art generation
│
├── templates/               # HTML templates for light and dark themes
│
└── main.go                  # Entry point of the application


Run the server:

    go run main.go

    Access the web application: Open a web browser and go to http://localhost:8080.

Configuration

The server configuration is managed by the config package. The default settings include:

    Port: :8080
    Template paths for light and dark themes: templates/index.html and templates/dark.html
    Banner path: banners/

These can be modified in internal/config/config.go or passed via environment variables as needed.
Usage

    Input your text into the provided text area.
    Select a banner style from the dropdown menu.
    Generate the ASCII art by clicking the Generate button.
    View the output and copy it as needed.
    Export the ASCII art by selecting a format (either .txt or .doc) and clicking the export button.

Error Handling

    Input validation ensures only Latin characters, numbers, and specified special characters are accepted.
    Proper HTTP status codes and user-friendly error messages are provided for invalid requests or server issues.

Code Highlights
Key Packages and Functions:

    models/PageData: Struct used for storing page data, including ASCII art and theme information.
    handlers/Handler: Contains methods for handling routes, including generating ASCII art and exporting files.
    service/AsciiService: Core service responsible for ASCII art generation and banner processing.
    config/Config: Stores configuration settings like port, template paths, and banner directory.

Templates

HTML templates are located in the templates/ directory and include:

    index.html: Template for the light theme.
    dark.html: Template for the dark theme.

Both templates are used with Go's html/template package for server-side rendering.
Future Enhancements

    Add support for more ASCII art styles and custom fonts.
    Enhance the UI/UX for better interaction and responsiveness.
    Provide more export formats like PDF or PNG.
    Implement user authentication for saving generated art.
