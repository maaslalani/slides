package code_test

import (
	"testing"

	"github.com/maaslalani/slides/internal/code"
)

// A markdown file saved with CRLF line endings must parse the same way as one
// with LF, otherwise its code blocks are never executed.
func TestParseCRLF(t *testing.T) {
	for _, md := range []string{
		"~~~go\r\nfmt.Println(\"Hello, world!\")\r\n~~~\r\n",
		"~~~go\r\nfmt.Println(\"Hello, world!\")\r\n~~~",
		"some text\r\n\r\n~~~go\r\nfmt.Println(\"Hello, world!\")\r\n~~~\r\n\r\nmore text\r\n",
	} {
		got, err := code.Parse(md)
		if err != nil {
			t.Errorf("Parse(%q) returned error: %v", md, err)
			continue
		}
		if len(got) != 1 {
			t.Errorf("Parse(%q) returned %d blocks, want 1", md, len(got))
			continue
		}
		if got[0].Language != "go" {
			t.Errorf("language = %q, want %q", got[0].Language, "go")
		}
		if want := `fmt.Println("Hello, world!")`; got[0].Code != want {
			t.Errorf("code = %q, want %q", got[0].Code, want)
		}
	}
}
