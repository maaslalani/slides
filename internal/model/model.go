package model

import (
	"bufio"
	_ "embed"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/atotto/clipboard"
	"github.com/maaslalani/slides/internal/file"
	"github.com/maaslalani/slides/internal/kitty"
	"github.com/maaslalani/slides/internal/navigation"
	"github.com/maaslalani/slides/internal/process"

	"charm.land/bubbles/v2/viewport"
	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
	"github.com/charmbracelet/glamour"
	uv "github.com/charmbracelet/ultraviolet"
	"github.com/maaslalani/slides/internal/code"
	"github.com/maaslalani/slides/internal/meta"
	"github.com/maaslalani/slides/styles"
)

var (
	//go:embed tutorial.md
	slidesTutorial []byte
	tabSpaces      = strings.Repeat(" ", 4)
)

const delimiter = "---\n"

// Model represents the model of this presentation, which contains all the
// state related to the current slides.
type Model struct {
	Slides   []string
	Page     int
	Author   string
	Date     string
	Theme    glamour.TermRendererOption
	Paging   string
	FileName string
	viewport viewport.Model
	buffer   string
	// VirtualText is used for additional information that is not part of the
	// original slides, it will be displayed on a slide and reset on page change
	VirtualText string
	Search      navigation.Search
	// images are the images that the terminal has, by their path in the
	// slides, it is nil unless the terminal supports the kitty graphics protocol
	images map[string]kitty.Image
	// cell is the size of a cell of the terminal in pixels
	cell uv.Size
	// placed is the sequence that last set the size of the images
	placed string
}

type fileWatchMsg struct{}

var fileInfo os.FileInfo

// Init initializes the model and begins watching the slides file for changes
// if it exists.
func (m Model) Init() tea.Cmd {
	query := tea.Raw(kitty.Query)
	if m.FileName == "" {
		return query
	}
	fileInfo, _ = os.Stat(m.FileName)
	return tea.Batch(query, fileWatchCmd())
}

func fileWatchCmd() tea.Cmd {
	return tea.Every(time.Second, func(t time.Time) tea.Msg {
		return fileWatchMsg{}
	})
}

// Load loads all of the content and metadata for the presentation.
func (m *Model) Load() error {
	var content string
	var err error

	if m.FileName != "" {
		content, err = readFile(m.FileName)
	} else {
		content, err = readStdin()
	}

	if err != nil {
		return err
	}

	content = strings.ReplaceAll(content, "\r", "")

	content = strings.TrimPrefix(content, delimiter)
	slides := splitSlides(content)

	metaData, exists := meta.New().Parse(slides[0])
	// If the user specifies a custom configuration options
	// skip the first "slide" since this is all configuration
	if exists && len(slides) > 1 {
		slides = slides[1:]
	}

	m.Slides = slides
	m.Author = metaData.Author
	m.Date = metaData.Date
	m.Paging = metaData.Paging
	if m.Theme == nil {
		m.Theme = styles.SelectTheme(metaData.Theme)
	}

	return nil
}

// splitSlides treats a separator inside a fenced code block as literal text.
func splitSlides(content string) []string {
	slides := make([]string, 0, strings.Count(content, "\n"+delimiter)+1)
	var fence string
	start, pos := 0, 0
	for line := range strings.Lines(content) {
		if marker, canClose := codeFence(line); marker != "" {
			if fence == "" {
				fence = marker
			} else if canClose && strings.HasPrefix(marker, fence) {
				fence = ""
			}
		} else if fence == "" && line == delimiter && pos > start {
			slides = append(slides, strings.TrimSuffix(content[start:pos], "\n"))
			start = pos + len(line)
		}
		pos += len(line)
	}
	return append(slides, content[start:])
}

// codeFence returns the opening marker and whether the line can also close a block.
func codeFence(line string) (marker string, canClose bool) {
	trimmed := strings.TrimLeft(line, " ")
	if len(line)-len(trimmed) > 3 || (!strings.HasPrefix(trimmed, "```") && !strings.HasPrefix(trimmed, "~~~")) {
		return "", false
	}

	info := strings.TrimLeft(trimmed, trimmed[:1])
	if trimmed[0] == '`' && strings.Contains(info, "`") {
		return "", false
	}
	return trimmed[:len(trimmed)-len(info)], strings.Trim(info, " \t\n") == ""
}

// Update updates the presentation model.
func (m Model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	m, cmd := m.update(msg)
	images := m.showImages(m.Page)
	// The images on the next slide are sent ahead, it is likely shown next
	ahead := m.showImages(m.Page + 1)
	return m, tea.Batch(cmd, images, ahead)
}

func (m Model) update(msg tea.Msg) (Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.viewport.SetWidth(msg.Width)
		m.viewport.SetHeight(msg.Height)
		return m, nil

	case tea.KeyPressMsg:
		keyPress := msg.String()

		if m.Search.Active {
			switch msg.String() {
			case "enter":
				// execute current buffer
				if m.Search.Query() != "" {
					m.Search.Execute(&m)
				} else {
					m.Search.Done()
				}
				// cancel search
				return m, nil
			case "ctrl+c", "esc":
				// quit command mode
				m.Search.SetQuery("")
				m.Search.Done()
				return m, nil
			}

			var cmd tea.Cmd
			m.Search.SearchTextInput, cmd = m.Search.SearchTextInput.Update(msg)
			return m, cmd
		}

		switch keyPress {
		case "/":
			// Begin search
			m.Search.Begin()
			m.Search.SearchTextInput.Focus()
			return m, nil
		case "ctrl+n":
			// Go to next occurrence
			m.Search.Execute(&m)
		case "ctrl+e":
			// Run code blocks
			blocks, err := code.Parse(m.Slides[m.Page])
			if err != nil {
				// We couldn't parse the code block on the screen
				m.VirtualText = "\n" + err.Error()
				return m, nil
			}
			var outs []string
			for _, block := range blocks {
				res := code.Execute(block)
				outs = append(outs, res.Out)
			}
			m.VirtualText = strings.Join(outs, "\n")
		case "y":
			blocks, err := code.Parse(m.Slides[m.Page])
			if err != nil {
				return m, nil
			}
			for _, b := range blocks {
				_ = clipboard.WriteAll(b.Code)
			}
			return m, nil
		case "ctrl+c", "q":
			var seq string
			for _, img := range m.images {
				seq += img.Delete()
			}
			return m, tea.Sequence(tea.Raw(seq), tea.Quit)
		default:
			newState := navigation.Navigate(navigation.State{
				Buffer:      m.buffer,
				Page:        m.Page,
				TotalSlides: len(m.Slides),
			}, keyPress)
			m.buffer = newState.Buffer
			m.SetPage(newState.Page)
		}

	case fileWatchMsg:
		newFileInfo, err := os.Stat(m.FileName)
		if err == nil && newFileInfo.ModTime() != fileInfo.ModTime() {
			fileInfo = newFileInfo
			_ = m.Load()
			if m.Page >= len(m.Slides) {
				m.Page = len(m.Slides) - 1
			}
		}
		return m, fileWatchCmd()

	case uv.KittyGraphicsEvent:
		// The terminal only replies to the query, the rest is sent quietly
		if string(msg.Payload) == "OK" {
			m.images = map[string]kitty.Image{}
		}

	case uv.CellSizeEvent:
		m.cell = uv.Size(msg)
	}
	return m, nil
}

// View renders the current slide in the presentation and the status bar which
// contains the author, date, and pagination information.
func (m Model) View() tea.View {
	content, _ := m.render()
	view := tea.NewView(content)
	view.AltScreen = true
	return view
}

// render returns the content of the view and the sequence that sets the size
// of the images in it.
func (m Model) render() (string, string) {
	r, _ := glamour.NewTermRenderer(m.Theme, glamour.WithWordWrap(m.viewport.Width()))
	slide := m.Slides[m.Page]
	slide = code.HideComments(slide)
	slide, images := kitty.Hide(slide, m.images)
	slide, err := r.Render(slide)
	slide = strings.ReplaceAll(slide, "\t", tabSpaces)
	slide += m.VirtualText
	if err != nil {
		slide = fmt.Sprintf("Error: Could not render markdown! (%v)", err)
	}
	slide = styles.Slide.Render(slide)

	var left string
	if m.Search.Active {
		// render search bar
		left = m.Search.SearchTextInput.View()
	} else {
		// render author and date
		left = styles.Author.Render(m.Author) + styles.Date.Render(m.Date)
	}

	right := styles.Page.Render(m.paging())
	status := styles.Status.Render(styles.JoinHorizontal(left, right, m.viewport.Width()))
	rows := m.viewport.Height() - lipgloss.Height(status) - lipgloss.Height(slide)
	slide, placed := kitty.Show(slide, images, m.cell, m.viewport.Width(), rows)
	return styles.JoinVertical(slide, status, m.viewport.Height()), placed
}

// showImages returns a command that sends the terminal the images on a slide
// that it does not have, and the size to draw them at.
func (m *Model) showImages(page int) tea.Cmd {
	if m.images == nil || m.cell.Width == 0 || page >= len(m.Slides) {
		return nil
	}
	paths := kitty.Parse(m.Slides[page])
	if len(paths) == 0 {
		return nil
	}

	var transmit []kitty.Image
	for _, path := range paths {
		if _, ok := m.images[path]; ok {
			continue
		}
		name := path
		if !filepath.IsAbs(name) {
			name = filepath.Join(filepath.Dir(m.FileName), name)
		}
		img, err := kitty.Open(name, len(m.images)+1)
		if err != nil {
			continue
		}
		m.images[path] = img
		transmit = append(transmit, img)
	}

	// A slide that is not shown only needs the images that the terminal lacks
	if len(transmit) == 0 && page != m.Page {
		return nil
	}
	slide := *m
	slide.SetPage(page)
	_, placed := slide.render()
	if len(transmit) == 0 && placed == m.placed {
		return nil
	}
	if page == m.Page {
		m.placed = placed
	}

	return func() tea.Msg {
		var seq strings.Builder
		for _, img := range transmit {
			s, _ := img.Transmit()
			seq.WriteString(s)
		}
		return tea.RawMsg{Msg: seq.String() + placed}
	}
}

func (m *Model) paging() string {
	switch strings.Count(m.Paging, "%d") {
	case 2:
		return fmt.Sprintf(m.Paging, m.Page+1, len(m.Slides))
	case 1:
		return fmt.Sprintf(m.Paging, m.Page+1)
	default:
		return m.Paging
	}
}

func readFile(path string) (string, error) {
	s, err := os.Stat(path)
	if err != nil {
		return "", errors.New("could not read file")
	}
	if s.IsDir() {
		return "", errors.New("can not read directory")
	}
	b, err := os.ReadFile(path)
	if err != nil {
		return "", err
	}
	content := string(b)

	// Pre-process slides if the file is executable to avoid
	// unintentional code execution when presenting slides
	if file.IsExecutable(s) {
		// Remove shebang if file has one
		if strings.HasPrefix(content, "#!") {
			content = strings.Join(strings.SplitN(content, "\n", 2)[1:], "\n")
		}

		content = process.Pre(content)
	}

	return content, err
}

func readStdin() (string, error) {
	stat, err := os.Stdin.Stat()
	if err != nil {
		return "", err
	}

	if stat.Mode()&os.ModeNamedPipe == 0 && stat.Size() == 0 {
		return string(slidesTutorial), nil
	}

	reader := bufio.NewReader(os.Stdin)
	var b strings.Builder

	for {
		r, _, err := reader.ReadRune()
		if err != nil && err == io.EOF {
			break
		}
		_, err = b.WriteRune(r)
		if err != nil {
			return "", err
		}
	}

	return b.String(), nil
}

// CurrentPage returns the current page the presentation is on.
func (m *Model) CurrentPage() int {
	return m.Page
}

// SetPage sets which page the presentation should render.
func (m *Model) SetPage(page int) {
	if m.Page == page {
		return
	}

	m.VirtualText = ""
	m.Page = page
}

// Pages returns all the slides in the presentation.
func (m *Model) Pages() []string {
	return m.Slides
}
