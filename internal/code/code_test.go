package code_test

import (
	"testing"

	"github.com/maaslalani/slides/internal/code"
)

func TestParse(t *testing.T) {
	tt := []struct {
		markdown string
		expected []code.Block
	}{
		// We can't put backticks ```
		// in multi-line strings, ~~~ instead
		{
			markdown: `
~~~ruby
puts "Hello, world!"
~~~
`,
			expected: []code.Block{
				{
					Code:     `puts "Hello, world!"`,
					Language: "ruby",
				},
			},
		},
		{
			markdown: `
~~~go
fmt.Println("Hello, world!")
~~~
`,
			expected: []code.Block{
				{
					Code:     `fmt.Println("Hello, world!")`,
					Language: "go",
				},
			},
		},
		{
			markdown: `
~~~python
print("Hello, world!")
~~~`,
			expected: []code.Block{
				{
					Code:     `print("Hello, world!")`,
					Language: "python",
				},
			},
		},
		{
			markdown: `
# Welcome to Slides

A terminal based presentation tool

~~~go
package main

import "fmt"

func main() {
  fmt.Println("Written in Go!")
}
~~~
`,
			expected: []code.Block{
				{
					Code: `package main

import "fmt"

func main() {
  fmt.Println("Written in Go!")
}`,
					Language: "go",
				},
			},
		},
		{
			markdown: `
# Slide 1
Just a regular slide, no code block
`,
			expected: nil,
		},
		{
			markdown: ``,
			expected: nil,
		},
		{
			markdown: `
~~~ruby
puts "Hello, world!"
~~~

~~~go
fmt.Println("Hello, world!")
~~~
`,
			expected: []code.Block{
				{
					Code:     `puts "Hello, world!"`,
					Language: "ruby",
				},
				{
					Code:     `fmt.Println("Hello, world!")`,
					Language: "go",
				},
			},
		},
	}

	for _, tc := range tt {
		blocks, _ := code.Parse(tc.markdown)
		if len(blocks) != len(tc.expected) {
			t.Errorf("parse fail: incorrect size of blocks")
		}
		for i, block := range blocks {
			expected := tc.expected[i]
			if block.Code != expected.Code {
				t.Log(block.Code)
				t.Log(expected.Code)
				t.Fatal("parse failed: incorrect code")
			}
			if block.Language != expected.Language {
				t.Fatalf("incorrect language, got %s, want %s", block.Language, expected.Language)
			}
		}
	}
}

// issue244Rust is the Rust program from issue #244, which failed to parse when
// the opening fence had whitespace around the language (e.g. "~~~rust ").
const issue244Rust = `fn main() {
  const N: usize = 10;
  let mut is_prime = [true;N];
  for p in 2..N {
    if is_prime[p] {
      let mut mul = 2;
      while let Some(num) = is_prime.get_mut(p * mul){
        *num = false;
        mul += 1;
      }
    }
  }

  println!("{:?}", is_prime.iter().enumerate().skip(2).filter_map(|(i,b)| b.then(|| i)).collect::<Vec<_>>());
}`

func TestParseFenceWhitespace(t *testing.T) {
	tests := []struct {
		name     string
		markdown string
		wantLang string
		wantCode string
	}{
		{
			name:     "trailing space after language",
			markdown: "~~~rust \nfn main() {}\n~~~\n",
			wantLang: "rust",
			wantCode: "fn main() {}",
		},
		{
			name:     "space after opening fence",
			markdown: "~~~ go\nfmt.Println(\"Hello, world!\")\n~~~\n",
			wantLang: "go",
			wantCode: `fmt.Println("Hello, world!")`,
		},
		{
			name:     "trailing spaces on closing fence",
			markdown: "~~~go\nfmt.Println(\"hi\")\n~~~   \n",
			wantLang: "go",
			wantCode: `fmt.Println("hi")`,
		},
		{
			name:     "issue 244 rust sample with padded fence",
			markdown: "~~~rust \n" + issue244Rust + "\n~~~\n",
			wantLang: "rust",
			wantCode: issue244Rust,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			blocks, err := code.Parse(tt.markdown)
			if err != nil {
				t.Fatalf("Parse(%q) returned error: %v", tt.markdown, err)
			}
			if len(blocks) != 1 {
				t.Fatalf("Parse(%q) returned %d blocks, want 1", tt.markdown, len(blocks))
			}
			if blocks[0].Language != tt.wantLang {
				t.Errorf("language = %q, want %q", blocks[0].Language, tt.wantLang)
			}
			if blocks[0].Code != tt.wantCode {
				t.Errorf("code = %q, want %q", blocks[0].Code, tt.wantCode)
			}
		})
	}
}
