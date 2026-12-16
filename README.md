# slides snap

[![slides](https://snapcraft.io/slides/badge.svg)](https://snapcraft.io/slides)

Snap packaging for [slides](https://github.com/maaslalani/slides) by Maas Lalani: a terminal based presentation tool. This repo only holds the snap. The snap is published straight to `latest/stable` for amd64, arm64, armhf, ppc64el and s390x (the last three cross-compiled on amd64).

![slides showing a code slide](store/screenshots/2-code.png)

## Install

```bash
sudo snap install slides
```

## Use

```bash
slides talk.md            # present a markdown file (edits show up live)
cat talk.md | slides      # or pipe it in
slides serve talk.md      # let others watch over ssh
```

Slides are separated by `---`. Keys: <kbd>space</kbd>/<kbd>l</kbd>/<kbd>n</kbd> next, <kbd>h</kbd>/<kbd>p</kbd> previous, <kbd>g</kbd><kbd>g</kbd>/<kbd>G</kbd> first/last, <kbd>/</kbd> search, <kbd>ctrl+e</kbd> run the code block on the slide, <kbd>q</kbd> quit. `store/demo/demo.md` is a small example deck.

## Notes

- **Version:** upstream's last tag, v0.9.0, is from 2022, and `main` carries fixes since. So this snap builds `main`, and its version says how far past the tag it is, for example `0.9.0+git57.658152a`.
- **Files:** `slides` can read files in your home folder (not hidden top-level folders) and anything piped into it.
- **Running code (`ctrl+e`):** it runs inside the snap's sandbox, so it can only use what the snap's base (Ubuntu 24.04 core) provides, such as `bash`. Languages you installed yourself (Go, Python packages and so on) aren't visible to it.
- **Rebuilds:** every Monday, so changes to upstream `main` show up within a week.

## Issues

Snap problems go [here](https://github.com/kz6fittycent/slides/issues). Bugs in slides itself go [upstream](https://github.com/maaslalani/slides/issues).

## Store assets

`store/` holds the listing art: `icon.svg`/`icon.png` (original art, 512×512), `banner.png` (2160×720, from `banner.py` and screenshot 2) and four screenshots in `store/screenshots/` (real xterm under Xvfb, see `shoot.sh`; the deck is `store/demo/demo.md`). They're uploaded by hand on the snapcraft.io Listing page.

## License

slides is [MIT](LICENSE), and so is this packaging.
