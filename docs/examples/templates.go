package examples

import (
	"io/fs"
	"path/filepath"
	"sort"
	"strings"
)

// Template categories.
const (
	CategoryStudy      = "study"
	CategoryCollection = "collection"
)

// Template holds metadata about an embedded template file.
type Template struct {
	ID       string
	Filename string
	Category string
	Format   string
}

// Templates returns the bundled study and collection templates in FS, sorted
// by category and then ID.
func Templates() []Template {
	var templates []Template

	_ = fs.WalkDir(FS, ".", func(path string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() {
			return nil
		}

		ext := filepath.Ext(path)
		if ext != ".json" && ext != ".yaml" && ext != ".yml" {
			return nil
		}

		name := strings.TrimSuffix(path, ext)

		category := Categorise(name)
		if category == "" {
			return nil
		}

		format := strings.TrimPrefix(ext, ".")
		if format == "yml" {
			format = "yaml"
		}

		templates = append(templates, Template{
			ID:       name,
			Filename: path,
			Category: category,
			Format:   format,
		})

		return nil
	})

	sort.Slice(templates, func(i, j int) bool {
		if templates[i].Category != templates[j].Category {
			return templates[i].Category < templates[j].Category
		}
		return templates[i].ID < templates[j].ID
	})

	return templates
}

// Categorise returns the category for a template based on its filename, or
// empty string if the file should be excluded.
func Categorise(name string) string {
	if strings.HasPrefix(name, "collection") {
		return CategoryCollection
	}
	if strings.HasPrefix(name, "study-") ||
		strings.HasPrefix(name, "standard-sample") ||
		strings.HasPrefix(name, "minimal-study") ||
		strings.HasPrefix(name, "multi-submission") ||
		strings.HasPrefix(name, "multiple-participant") ||
		strings.HasPrefix(name, "star-") {
		return CategoryStudy
	}
	return ""
}
