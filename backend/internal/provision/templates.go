package provision

import (
	"bytes"
	"embed"
	"fmt"
	"path/filepath"
	"text/template"
)

//go:embed templates/*.tmpl
var templatesFS embed.FS

type TemplateData struct {
	SiteName     string
	Domain       string
	CurrentPath  string
	SharedPath   string
	PHPPool      string
	UnixUser     string
	NodePort     int
	StartCommand string
}

func RenderTemplate(name string, data TemplateData) (string, error) {
	tmplPath := filepath.Join("templates", name)
	tmpl, err := template.ParseFS(templatesFS, tmplPath)
	if err != nil {
		return "", fmt.Errorf("parse template %s: %w", name, err)
	}

	var out bytes.Buffer
	if err := tmpl.Execute(&out, data); err != nil {
		return "", fmt.Errorf("execute template %s: %w", name, err)
	}

	return out.String(), nil
}
