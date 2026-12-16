#!/bin/bash
# shoot.sh OUT.png FONTSIZE WAIT cmd args...  - slides in a real xterm under Xvfb, 1440x1080 (run in devbox)
# Run from a folder holding store/demo/demo.md (as ~/demo.md for a clean title).
# Color: xterm sets its own TERM (plain "xterm"), which makes bubbletea apps drop colors, so TERM/COLORTERM are set inside the window.
# Needs Xvfb, xterm, xdotool, ImageMagick, Ubuntu Mono. Env KEYS="..." = xdotool keys sent before the shot.
here=$(cd "$(dirname "$0")" && pwd)
out=$1 fs=$2 wait=$3; shift 3
# soft 16-color palette (the TUI's ANSI colors)
PAL=(); i=0; for c in '#465063' '#f7768e' '#9ece6a' '#e0af68' '#7aa2f7' '#bb9af7' '#7dcfff' '#c0caf5' \
  '#41536a' '#ff8fa3' '#b9f27c' '#ffc777' '#9ab8ff' '#c9a9ff' '#a4e1ff' '#e6eef4'; do PAL+=(-xrm "XTerm*color$i: $c"); i=$((i+1)); done
D=:92; SIZE=${SIZE:-1440x1080}
Xvfb $D -screen 0 ${SIZE:-1440x1080}x24 >/dev/null 2>&1 & XV=$!; sleep 1.5
DISPLAY=$D LC_ALL=C.UTF-8 TERM=${XTERM_TERM:-xterm-256color} COLORTERM=truecolor xterm -xrm 'XTerm*directColor: true' -geometry 80x24+0+0 -fa 'Ubuntu Mono' -fs "$fs" \
  -bg "${BG:-#0c0c10}" -fg '#e6eef4' "${PAL[@]}" -bc -b "${BORDER:-0}" +sb -T slides -e bash -c 'export TERM=xterm-256color COLORTERM=truecolor; sleep 1; exec "$@"' sh "$@" & XT=$!
sleep 0.6; DISPLAY=$D xdotool search --sync --class xterm windowsize ${SIZE%x*} ${SIZE#*x}
sleep "$wait"
[ -n "$KEYS" ] && { DISPLAY=$D xdotool key --delay 150 $KEYS; sleep 1.5; }
DISPLAY=$D import -window root "$out"; kill $XT $XV 2>/dev/null; wait 2>/dev/null
