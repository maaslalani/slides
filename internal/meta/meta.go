// Package meta implements markdown frontmatter parsing for simple
// slides configuration
package meta

import (
	"os"
	"os/user"
	"strings"
	"time"

	"gopkg.in/yaml.v2"
)

// Temporary structure to differentiate values not present in the YAML header
// from values set to empty strings in the YAML header. We replace values not
// set by defaults values when parsing a header.
type parsedMeta struct {
	Theme  *string `yaml:"theme"`
	Author *string `yaml:"author"`
	Date   *string `yaml:"date"`
	Paging *string `yaml:"paging"`
}

// Meta contains all of the data to be parsed
// out of a markdown file's header section
type Meta struct {
	Theme  string
	Author string
	Date   string
	Paging string
}

// New creates a new instance of the
// slideshow meta header object
func New() *Meta {
	return &Meta{}
}

// Parse parses metadata from a slideshows header slide
// including theme information
//
// If no front matter is provided, it will fallback to the default theme and
// return false to acknowledge that there is no front matter in this slide
func (m *Meta) Parse(header string) (*Meta, bool) {
	fallback := &Meta{
		Theme:  defaultTheme(),
		Author: defaultAuthor(),
		Date:   defaultDate(),
		Paging: defaultPaging(),
	}

	// A header made only of comments or blank lines (e.g. a first slide that
	// is just "# Title") is valid YAML but is a regular slide, not front matter.
	headerBytes := []byte(header)
	var keys map[string]interface{}
	if err := yaml.Unmarshal(headerBytes, &keys); err != nil {
		// Values like `paging: %d / %d` are rejected because they start with a
		// character YAML does not allow at the start of a plain scalar. Quote
		// those values and retry so the header is still recognised.
		headerBytes = []byte(quoteInvalidScalars(header))
		if err := yaml.Unmarshal(headerBytes, &keys); err != nil {
			return fallback, false
		}
	}
	if len(keys) == 0 && strings.TrimSpace(header) != "" {
		return fallback, false
	}

	var tmp parsedMeta
	if err := yaml.Unmarshal(headerBytes, &tmp); err != nil {
		return fallback, false
	}

	if tmp.Theme != nil {
		m.Theme = *tmp.Theme
	} else {
		m.Theme = fallback.Theme
	}

	if tmp.Author != nil {
		m.Author = *tmp.Author
	} else {
		m.Author = fallback.Author
	}

	if tmp.Date != nil {
		parsedDate := parseDate(*tmp.Date)
		if parsedDate == *tmp.Date {
			m.Date = *tmp.Date
		} else {
			m.Date = time.Now().Format(parsedDate)
		}
	} else {
		m.Date = fallback.Date
	}

	if tmp.Paging != nil {
		m.Paging = *tmp.Paging
	} else {
		m.Paging = fallback.Paging
	}

	return m, true
}

// scalarKeys are the supported metadata keys that hold scalar values.
var scalarKeys = map[string]bool{
	"theme":  true,
	"author": true,
	"date":   true,
	"paging": true,
}

// quoteInvalidScalars single-quotes unquoted values of the supported metadata
// keys when they start with a character YAML does not allow at the start of a
// plain scalar (for example `paging: %d / %d`). Valid headers are left as-is.
func quoteInvalidScalars(header string) string {
	lines := strings.Split(header, "\n")
	for i, line := range lines {
		trimmed := strings.TrimLeft(line, " \t")
		colon := strings.IndexByte(trimmed, ':')
		if colon <= 0 || !scalarKeys[strings.TrimSpace(trimmed[:colon])] {
			continue
		}
		value := strings.TrimLeft(trimmed[colon+1:], " \t")
		if value == "" || !strings.ContainsRune("%@`", rune(value[0])) {
			continue
		}
		quoted := "'" + strings.ReplaceAll(value, "'", "''") + "'"
		lines[i] = line[:len(line)-len(trimmed)] + trimmed[:colon+1] + " " + quoted
	}
	return strings.Join(lines, "\n")
}

func defaultTheme() string {
	theme := os.Getenv("GLAMOUR_STYLE")
	if theme == "" {
		return "default"
	}
	return theme
}

func defaultAuthor() string {
	user, err := user.Current()
	if err != nil {
		return ""
	}

	return user.Name
}

func defaultDate() string {
	return time.Now().Format(parseDate("YYYY-MM-DD"))
}

func defaultPaging() string {
	return "Slide %d / %d"
}

func parseDate(value string) string {
	pairs := [][]string{
		{"YYYY", "2006"},
		{"YY", "06"},
		{"MMMM", "January"},
		{"MMM", "Jan"},
		{"MM", "01"},
		{"mm", "1"},
		{"DD", "02"},
		{"dd", "2"},
	}

	for _, p := range pairs {
		value = strings.ReplaceAll(value, p[0], p[1])
	}
	return value
}
