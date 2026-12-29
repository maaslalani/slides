package model

import (
	"image"
	"image/png"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
	uv "github.com/charmbracelet/ultraviolet"
	"github.com/maaslalani/slides/internal/navigation"
	"github.com/stretchr/testify/assert"
)

func TestFileWatchReloadsEachViewer(t *testing.T) {
	path := filepath.Join(t.TempDir(), "slides.md")
	if err := os.WriteFile(path, []byte("# Original"), 0600); err != nil {
		t.Fatal(err)
	}
	presentation := Model{FileName: path}
	if err := presentation.Load(); err != nil {
		t.Fatal(err)
	}

	// Each viewer starts with a copy of the same presentation.
	first, second := presentation, presentation
	first.Init()
	second.Init()
	if err := os.WriteFile(path, []byte("# Updated"), 0600); err != nil {
		t.Fatal(err)
	}
	// Give the edit a distinct timestamp without waiting for a clock tick.
	edited := time.Unix(1700000000, 0)
	if err := os.Chtimes(path, edited, edited); err != nil {
		t.Fatal(err)
	}

	first, _ = first.update(fileWatchMsg{})
	second, _ = second.update(fileWatchMsg{})
	assert.Equal(t, []string{"# Updated"}, first.Slides)
	assert.Equal(t, []string{"# Updated"}, second.Slides)
}

func TestImages(t *testing.T) {
	dir := t.TempDir()
	for _, name := range []string{"image.png", "ahead.png"} {
		f, err := os.Create(filepath.Join(dir, name))
		if err != nil {
			t.Fatal("failed to create file")
		}
		defer f.Close()
		if err := png.Encode(f, image.NewRGBA(image.Rect(0, 0, 200, 100))); err != nil {
			t.Fatal("failed to encode image")
		}
	}

	slides := "# One\n\n![img](./image.png)\n---\n# Two\n---\n# Three\n\n![img](./ahead.png)\n---\n# Four\n\n![img](./afilethatdoesntexist.png)\n"
	fileName := filepath.Join(dir, "slides.md")
	if err := os.WriteFile(fileName, []byte(slides), 0600); err != nil {
		t.Fatal("failed to write file")
	}

	m := Model{FileName: fileName, Search: navigation.NewSearch()}
	assert.NoError(t, m.Load())

	// Each message is sent to the model that the previous message updated
	tests := []struct {
		name     string
		msg      tea.Msg
		transmit bool
		place    bool
		shown    bool
	}{
		{name: "Wait for the terminal", msg: tea.WindowSizeMsg{Width: 80, Height: 24}},
		{name: "Wait for the size of a cell", msg: uv.KittyGraphicsEvent{Payload: []byte("OK")}},
		{name: "Transmit the image", msg: uv.CellSizeEvent{Width: 10, Height: 20}, transmit: true, place: true, shown: true},
		{name: "Transmit the image on the next slide ahead", msg: tea.KeyPressMsg{Code: 'l', Text: "l"}, transmit: true, place: true},
		{name: "Show the image that the terminal has", msg: tea.KeyPressMsg{Code: 'h', Text: "h"}, shown: true},
		{name: "Place the image in a smaller window", msg: tea.WindowSizeMsg{Width: 40, Height: 12}, place: true, shown: true},
		{name: "Show no image that does not exist", msg: tea.KeyPressMsg{Code: 'G', Text: "G"}},
		{name: "Show the image that was sent ahead", msg: tea.KeyPressMsg{Code: 'h', Text: "h"}, place: true, shown: true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			updated, cmd := m.Update(tt.msg)
			m = updated.(Model)

			var sent string
			if cmd != nil {
				sent = cmd().(tea.RawMsg).Msg.(string)
			}
			assert.Equal(t, tt.transmit, strings.Contains(sent, "f=100"))
			assert.Equal(t, tt.place, strings.Contains(sent, "a=p"))

			content := m.View().Content
			assert.Equal(t, tt.shown, strings.Contains(content, "\U0010EEEE"))
			// The status bar starts on the last line of the slide, an image
			// must not move it
			assert.Equal(t, m.viewport.Height()-1, lipgloss.Height(content))
		})
	}
}
