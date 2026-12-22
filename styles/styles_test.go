package styles_test

import (
	"testing"

	"github.com/charmbracelet/glamour"
	"github.com/charmbracelet/glamour/ansi"
	glamourstyles "github.com/charmbracelet/glamour/styles"
	"github.com/maaslalani/slides/styles"
	"github.com/stretchr/testify/assert"
)

func TestCodeThemeOverride(t *testing.T) {
	t.Setenv("NO_COLOR", "")
	render := func(base, name, input string) string {
		t.Helper()
		t.Setenv("SLIDES_THEME", name)
		renderer, err := glamour.NewTermRenderer(styles.SelectTheme(base))
		assert.NoError(t, err)
		output, err := renderer.Render(input)
		assert.NoError(t, err)
		return output
	}
	code := "```go\nvar count = 42\n```"
	for _, base := range []string{"dark", "./theme.json"} {
		original := render(base, "", code)
		assert.NotEqual(t, original, render(base, "monokai", code))
		assert.Equal(t, original, render(base, "no-such-theme", code))
		assert.Equal(t, render(base, "", "# Title"), render(base, "monokai", "# Title"))
	}
	assert.Equal(t, render("notty", "", code), render("notty", "monokai", code))
	t.Setenv("NO_COLOR", "1")
	assert.Equal(t, render("dark", "", code), render("dark", "monokai", code))
}

func TestSelectTheme(t *testing.T) {
	tests := []struct {
		name    string
		theme   string
		want    ansi.StyleConfig
		wantErr bool
	}{
		{name: "Select dark theme", theme: "dark", want: glamourstyles.DarkStyleConfig, wantErr: false},
		{name: "Select light theme", theme: "light", want: glamourstyles.LightStyleConfig, wantErr: false},
		{name: "Select ascii theme", theme: "ascii", want: glamourstyles.ASCIIStyleConfig, wantErr: false},
		{name: "Select notty theme", theme: "notty", want: glamourstyles.NoTTYStyleConfig, wantErr: false},
		{name: "Select theme with error", theme: "notty", want: glamourstyles.DarkStyleConfig, wantErr: true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Execute the theme selection and ensure
			// it returns a non-nil theme
			selectedTheme := styles.SelectTheme(tt.theme)
			assert.NotNil(t, selectedTheme)

			// Initialize renderers to compare output
			gotRenderer, _ := glamour.NewTermRenderer(selectedTheme)
			wantRenderer, _ := glamour.NewTermRenderer(glamour.WithStyles(tt.want))

			// Render a the same string with two different
			// renderers
			gotOutput, _ := gotRenderer.Render(tt.name)
			wantOutput, _ := wantRenderer.Render(tt.name)

			// Inject exception to ensure a style that doesn't match
			// it's associated string
			if tt.wantErr {
				assert.NotEqual(t, wantOutput, gotOutput)
				return
			}

			// Ensure they both match
			assert.Equal(t, wantOutput, gotOutput)
		})
	}
}

func TestSelectTheme_file(t *testing.T) {
	tests := []struct {
		name       string
		theme      string
		fileExists bool
	}{
		{name: "Select custom theme json", theme: "./theme.json", fileExists: true},
		{name: "Use an invalid filepath", theme: "./someinvalidfile.toml", fileExists: false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Successfully return a theme if a file exists
			assert.NotNil(t, styles.SelectTheme(tt.theme))

			// Successfully return a theme if a file doesn't exist
			if !tt.fileExists {
				assert.NotNil(t, styles.SelectTheme(tt.theme))
			}
		})
	}
}
