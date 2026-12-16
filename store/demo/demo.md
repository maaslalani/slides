---
author: A. Presenter
date: December 2026
paging: Slide %d / %d
---

# Slides in your terminal

A whole talk in one markdown file.

* Write it in any editor
* Present it with `slides demo.md`
* Edits show up live while you present

---

## Code looks like code

```go
package main

import "fmt"

func main() {
    for i := 3; i > 0; i-- {
        fmt.Println(i, "...")
    }
    fmt.Println("liftoff")
}
```

---

## Run it from the slide

Press `ctrl+e` and the output appears below.

```bash
echo "Today is $(date +%A)"
uname -sm
```

---

## Tables and lists work too

| Shortcut      | Does                |
|---------------|---------------------|
| space, l, n   | next slide          |
| h, p          | previous slide      |
| gg / G        | first / last slide  |
| ctrl+e        | run the code block  |
| /             | search the slides   |

> Tip: pipe a file in with `cat talk.md | slides`
