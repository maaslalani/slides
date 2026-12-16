"""Snap Store banner (2160x720, 3:1) for slides: a crop of a real slides screenshot in a terminal window.

Regenerate (in devbox; needs Pillow, rsvg-convert, Ubuntu Sans/Mono fonts):
    python3 banner.py screenshots/2-code.png banner.png
"""
import subprocess, sys, io
from PIL import Image, ImageDraw, ImageFont

W, H = 2160, 720
SANS = "/usr/share/fonts/truetype/ubuntu/UbuntuSans[wdth,wght].ttf"
MONO = "/usr/share/fonts/truetype/ubuntu/UbuntuMono[wght].ttf"
HERE = __file__.rsplit("/", 1)[0] if "/" in __file__ else "."
SHOT = sys.argv[1]
CROP = (0, 0, 1100, 748)  # px of the 1440x1080 screenshot

def sans(size, weight):
    f = ImageFont.truetype(SANS, size); f.set_variation_by_name(weight); return f

def mono(size, weight="Regular"):
    f = ImageFont.truetype(MONO, size); f.set_variation_by_name(weight); return f

im = Image.new("RGB", (W, H))
d = ImageDraw.Draw(im)
# warm charcoal, like the icon
top, bot = (24, 19, 23), (64, 50, 60)
for y in range(H):
    t = y / (H - 1)
    d.line([(0, y), (W, y)], fill=tuple(round(a + (b - a) * t) for a, b in zip(top, bot)))

# icon, rendered from the same SVG as the store icon
png = subprocess.run(["rsvg-convert", "-w", "150", f"{HERE}/icon.svg"], capture_output=True, check=True).stdout
icon = Image.open(io.BytesIO(png)).convert("RGBA")
im.paste(icon, (140, 118), icon)

d.text((318, 238), "slides", font=sans(140, "Bold"), fill=(255, 138, 92), anchor="ls")
d.text((146, 370), "Presentations in your terminal.", font=sans(52, "Medium"), fill=(226, 232, 242), anchor="ls")
d.text((146, 445), "Write markdown, present it, run the code live.", font=sans(42, "Regular"), fill=(206, 190, 200), anchor="ls")
d.text((148, 560), "snap install slides", font=mono(42), fill=(126, 224, 168), anchor="ls")

# terminal window
tx0, ty0, tx1, ty1 = 1250, 60, 2060, 660
d.rounded_rectangle([tx0 + 10, ty0 + 14, tx1 + 10, ty1 + 14], 22, fill=(12, 9, 11))
d.rounded_rectangle([tx0, ty0, tx1, ty1], 22, fill=(12, 12, 16), outline=(120, 90, 100), width=2)
d.rounded_rectangle([tx0, ty0, tx1, ty0 + 52], 22, fill=(66, 52, 62))
d.rectangle([tx0, ty0 + 30, tx1, ty0 + 52], fill=(66, 52, 62))
for i, c in enumerate([(237, 106, 94), (245, 191, 79), (98, 197, 84)]):
    cx = tx0 + 34 + i * 34; d.ellipse([cx - 10, ty0 + 16, cx + 10, ty0 + 36], fill=c)
d.text(((tx0 + tx1) / 2, ty0 + 26), "slides", font=sans(26, "Medium"), fill=(226, 210, 218), anchor="mm")

# window content: a crop of a real jqp screenshot (query bar, input pane, output pane)
shot = Image.open(SHOT).convert("RGB").crop(CROP)
iw, ih = tx1 - tx0 - 4, ty1 - ty0 - 54
shot = shot.resize((iw, round(shot.height * iw / shot.width)), Image.LANCZOS).crop((0, 0, iw, ih))
mask = Image.new("L", shot.size, 0)
ImageDraw.Draw(mask).rounded_rectangle([0, -40, iw - 1, ih - 1], 20, fill=255)
im.paste(shot, (tx0 + 2, ty0 + 52), mask)
im.save(sys.argv[2], optimize=True)
