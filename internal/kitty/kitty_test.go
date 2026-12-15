package kitty

import (
	"bytes"
	"crypto/rand"
	"encoding/base64"
	"fmt"
	"image"
	"image/color"
	"image/jpeg"
	"image/png"
	"io"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"

	"charm.land/lipgloss/v2"
	uv "github.com/charmbracelet/ultraviolet"
	"github.com/charmbracelet/x/ansi"
	"github.com/stretchr/testify/assert"
)

func TestParse(t *testing.T) {
	tests := []struct {
		name     string
		markdown string
		want     []string
	}{
		{name: "Parse an image", markdown: "# Slide\n\n![img](./path.png)\n", want: []string{"./path.png"}},
		{name: "Parse an image with a title", markdown: `![img](a.jpg "title")`, want: []string{"a.jpg"}},
		{name: "Parse a path with spaces", markdown: "![img](<my images/a (1).png>)", want: []string{"my images/a (1).png"}},
		{name: "Parse an image in a list", markdown: "- item\n  ![img](a.gif)", want: []string{"a.gif"}},
		{name: "Skip an image in a code block", markdown: "```\n![img](a.png)\n```\n~~~md\n![img](b.png)\n~~~\n![img](c.png)", want: []string{"c.png"}},
		{name: "Skip an image inside a line", markdown: "See ![img](a.png)\n`![img](b.png)`\n\\![img](c.png)", want: nil},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			assert.Equal(t, tt.want, Parse(tt.markdown))
		})
	}
}

func TestHide(t *testing.T) {
	images := map[string]Image{"a.png": {ID: 1}}

	// Only the images that are known by their path are replaced
	markdown, hidden := Hide("text\n![img](a.png)\n![img](b.png)", images)
	assert.Equal(t, "text\n\n"+token+"\n\n![img](b.png)", markdown)
	assert.Equal(t, []Image{{ID: 1}}, hidden)
}

func TestShow(t *testing.T) {
	small := Image{ID: 1, Width: 200, Height: 100}
	large := Image{ID: 2, Width: 1920, Height: 1080}

	// The cols and rows that are wanted are the size of each image
	tests := []struct {
		name               string
		images             []Image
		cols, rows         int
		wantCols, wantRows int
	}{
		{name: "Show an image at its size", images: []Image{small}, cols: 86, rows: 19, wantCols: 20, wantRows: 5},
		{name: "Fit an image in the rows", images: []Image{large}, cols: 86, rows: 19, wantCols: 71, wantRows: 20},
		{name: "Fit an image in the columns", images: []Image{large}, cols: 46, rows: 49, wantCols: 40, wantRows: 11},
		{name: "Share the rows between images", images: []Image{large, large}, cols: 86, rows: 18, wantCols: 36, wantRows: 10},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Each image is on a line with a margin of three columns
			slide := strings.TrimSuffix(strings.Repeat("   "+token+"\n", len(tt.images)), "\n")
			slide, placed := Show(slide, tt.images, uv.Size{Width: 10, Height: 20}, tt.cols, tt.rows)

			assert.Equal(t, 3+tt.wantCols, lipgloss.Width(slide))
			assert.Equal(t, len(tt.images)*tt.wantRows, lipgloss.Height(slide))
			assert.Equal(t, len(tt.images), strings.Count(placed, fmt.Sprintf("U=1,c=%d,r=%d,a=p", tt.wantCols, tt.wantRows)))
		})
	}
}

func TestShowDraws(t *testing.T) {
	tests := []struct {
		id   int
		want color.Color
	}{
		{id: 1, want: ansi.BasicColor(1)},
		{id: 42, want: ansi.IndexedColor(42)},
		{id: 300, want: color.RGBA{R: 0, G: 1, B: 44, A: 255}},
	}
	for _, tt := range tests {
		t.Run(fmt.Sprint(tt.id), func(t *testing.T) {
			img := Image{ID: tt.id, Width: 20, Height: 20}
			slide, _ := Show(" "+token, []Image{img}, uv.Size{Width: 10, Height: 20}, 80, 0)

			// The renderer must keep each placeholder in a cell of its own,
			// and the color that the terminal reads the ID of the image from
			buf := uv.NewScreenBuffer(4, 1)
			uv.NewStyledString(slide).Draw(buf, buf.Bounds())
			for x, want := range strings.SplitAfter(placeholder(2, 1), "\u0305\u0305") {
				cell := buf.CellAt(x+1, 0)
				assert.Equal(t, want, cell.Content)
				assert.Equal(t, 1, cell.Width)
				assert.Equal(t, tt.want, cell.Style.Fg)
			}
		})
	}
}

func TestTransmit(t *testing.T) {
	// The noise keeps the image from fitting in one chunk
	m := image.NewRGBA(image.Rect(0, 0, 64, 64))
	rand.Read(m.Pix)
	chunks := regexp.MustCompile("\x1b_G[^;]*;([^\x1b]*)\x1b\\\\")

	tests := []struct {
		name   string
		encode func(w io.Writer) error
	}{
		{name: "image.png", encode: func(w io.Writer) error { return png.Encode(w, m) }},
		{name: "image.jpg", encode: func(w io.Writer) error { return jpeg.Encode(w, m, nil) }},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			path := filepath.Join(t.TempDir(), tt.name)
			f, err := os.Create(path)
			if err != nil {
				t.Fatal("failed to create file")
			}
			defer f.Close()
			if err := tt.encode(f); err != nil {
				t.Fatal("failed to encode image")
			}

			img, err := Open(path, 7)
			assert.NoError(t, err)
			assert.Equal(t, Image{ID: 7, Path: path, Width: 64, Height: 64}, img)

			seq, err := img.Transmit()
			assert.NoError(t, err)
			assert.True(t, strings.HasPrefix(seq, "\x1b_Gf=100,q=2,i=7,m=1;"))

			// The chunks hold a PNG as it is, and any other image as a PNG
			var payload strings.Builder
			for _, chunk := range chunks.FindAllStringSubmatch(seq, -1) {
				assert.LessOrEqual(t, len(chunk[1]), 4096)
				payload.WriteString(chunk[1])
			}
			data, err := base64.StdEncoding.DecodeString(payload.String())
			assert.NoError(t, err)
			file, _ := os.ReadFile(path)
			assert.Equal(t, tt.name == "image.png", bytes.Equal(file, data))
			_, format, _ := image.DecodeConfig(bytes.NewReader(data))
			assert.Equal(t, "png", format)
			assert.Equal(t, "\x1b_Gq=2,i=7,d=I,a=d\x1b\\", img.Delete())
		})
	}

	_, err := Open("afilethatdoesntexist.png", 1)
	assert.Error(t, err)
}
