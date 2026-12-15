// Package kitty implements displaying the images in slides with the kitty
// graphics protocol
package kitty

import (
	"bytes"
	"encoding/base64"
	"image"
	_ "image/gif"
	_ "image/jpeg"
	"image/png"
	"math"
	"os"
	"regexp"
	"strconv"
	"strings"

	"charm.land/lipgloss/v2"
	uv "github.com/charmbracelet/ultraviolet"
	"github.com/charmbracelet/x/ansi"
	ansikitty "github.com/charmbracelet/x/ansi/kitty"
)

// Query asks the terminal whether it supports the kitty graphics protocol and
// for the size of its cells in pixels.
var Query = ansi.KittyGraphics([]byte("AAAA"), "i=31", "s=1", "v=1", "a=q", "t=d", "f=24") + ansi.WindowOp(16)

// re matches a line of markdown that has only an image on it.
var re = regexp.MustCompile(`^( {0,3})!\[[^\]]*\]\((?:<([^>]+)>|([^)\s]+))[^)]*\)\s*$`)

// token stands for an image while the markdown around it is rendered.
const token = string(ansikitty.Placeholder)

// cells is how many rows or columns of an image the placeholders can address.
const cells = 297

// Image represents an image that the terminal can display.
type Image struct {
	ID     int
	Path   string
	Width  int
	Height int
}

// Open returns the image at the given path, which the terminal will know by
// the given ID.
func Open(path string, id int) (Image, error) {
	f, err := os.Open(path)
	if err != nil {
		return Image{}, err
	}
	defer f.Close()

	config, _, err := image.DecodeConfig(f)
	return Image{ID: id, Path: path, Width: config.Width, Height: config.Height}, err
}

// Transmit returns the sequence that sends the image to the terminal.
func (i Image) Transmit() (string, error) {
	data, err := os.ReadFile(i.Path)
	if err != nil {
		return "", err
	}

	// The terminal reads a PNG as it is, the rest are slow to encode as one.
	if !bytes.HasPrefix(data, []byte("\x89PNG\r\n\x1a\n")) {
		m, _, err := image.Decode(bytes.NewReader(data))
		if err != nil {
			return "", err
		}
		var buf bytes.Buffer
		if err := png.Encode(&buf, m); err != nil {
			return "", err
		}
		data = buf.Bytes()
	}

	options := ansikitty.Options{ID: i.ID, Format: ansikitty.PNG, Quite: 2}
	opts := options.Options()
	payload := base64.StdEncoding.EncodeToString(data)
	var seq strings.Builder
	for len(payload) > ansikitty.MaxChunkSize {
		seq.WriteString(ansi.KittyGraphics([]byte(payload[:ansikitty.MaxChunkSize]), append(opts, "m=1")...))
		// The chunks after the first only say whether more follow.
		payload, opts = payload[ansikitty.MaxChunkSize:], []string{"q=2"}
	}
	seq.WriteString(ansi.KittyGraphics([]byte(payload), append(opts, "m=0")...))
	return seq.String(), nil
}

// Delete returns the sequence that removes the image from the terminal.
func (i Image) Delete() string {
	options := ansikitty.Options{
		Action:          ansikitty.Delete,
		Delete:          ansikitty.DeleteID,
		DeleteResources: true,
		ID:              i.ID,
		Quite:           2,
	}
	return ansi.KittyGraphics(nil, options.Options()...)
}

// place returns the sequence that makes the terminal draw the image over
// placeholders that span the given columns and rows.
func (i Image) place(cols, rows int) string {
	options := ansikitty.Options{
		Action:           ansikitty.Put,
		ID:               i.ID,
		PlacementID:      1,
		VirtualPlacement: true,
		Columns:          cols,
		Rows:             rows,
		Quite:            2,
	}
	return ansi.KittyGraphics(nil, options.Options()...)
}

// fit returns the columns and rows that the image spans when it is scaled
// down to fit within the given columns and rows.
func (i Image) fit(cell uv.Size, cols, rows int) (int, int) {
	cols, rows = min(cols, cells), min(rows, cells)
	scale := min(1, float64(cols*cell.Width)/float64(i.Width), float64(rows*cell.Height)/float64(i.Height))
	return max(1, int(math.Round(scale*float64(i.Width)/float64(cell.Width)))),
		max(1, int(math.Round(scale*float64(i.Height)/float64(cell.Height))))
}

// placeholder returns the text that the terminal draws an image over, each
// cell of it marked with the row and column of the image that belongs there.
func placeholder(cols, rows int) string {
	var s strings.Builder
	for r := range rows {
		for c := range cols {
			s.WriteRune(ansikitty.Placeholder)
			s.WriteRune(ansikitty.Diacritic(r))
			s.WriteRune(ansikitty.Diacritic(c))
		}
		s.WriteByte('\n')
	}
	return strings.TrimSuffix(s.String(), "\n")
}

// scan replaces each image in the markdown, which is alone on a line and not
// in a code block, with a token if hide returns true for its path.
func scan(markdown string, hide func(path string) bool) string {
	var code bool
	lines := strings.Split(markdown, "\n")
	for i, line := range lines {
		// shortcut: every fence toggles a code block, so a fence nested in a
		// longer fence is misread, track the fence length if slides need it.
		if s := strings.TrimSpace(line); strings.HasPrefix(s, "```") || strings.HasPrefix(s, "~~~") {
			code = !code
		}
		if m := re.FindStringSubmatch(line); m != nil && !code && hide(m[2]+m[3]) {
			// The blank lines keep the token out of the paragraphs around it.
			lines[i] = "\n" + m[1] + token + "\n"
		}
	}
	return strings.Join(lines, "\n")
}

// Parse takes some markdown and returns the paths of the images to be
// displayed.
func Parse(markdown string) []string {
	var paths []string
	scan(markdown, func(path string) bool {
		paths = append(paths, path)
		return false
	})
	return paths
}

// Hide replaces the images in the markdown, which are known by their path,
// with tokens and returns the images that it replaced. Show puts the images
// back after the markdown is rendered.
func Hide(markdown string, images map[string]Image) (string, []Image) {
	var hidden []Image
	markdown = scan(markdown, func(path string) bool {
		img, ok := images[path]
		if ok {
			hidden = append(hidden, img)
		}
		return ok
	})
	return markdown, hidden
}

// Show replaces the tokens in a rendered slide with the images that Hide
// replaced. The images fit the given columns and share the given rows, which
// are the rows that the slide has left. It also returns the sequence that
// makes the terminal draw the images at that size.
func Show(slide string, images []Image, cell uv.Size, cols, rows int) (string, string) {
	if len(images) == 0 {
		return slide, ""
	}
	rows = rows/len(images) + 1

	var placed strings.Builder
	lines := strings.Split(slide, "\n")
	for i, line := range lines {
		x := strings.Index(line, token)
		if x < 0 || len(images) == 0 {
			continue
		}
		img := images[0]
		images = images[1:]

		// The image keeps the margin of its line on both sides.
		x = lipgloss.Width(line[:x])
		c, r := img.fit(cell, cols-2*x, rows)
		// The terminal reads the ID of the image from the color.
		style := lipgloss.NewStyle().MarginLeft(x).Foreground(lipgloss.Color(strconv.Itoa(img.ID)))
		lines[i] = style.Render(placeholder(c, r))
		placed.WriteString(img.place(c, r))
	}
	return strings.Join(lines, "\n"), placed.String()
}
