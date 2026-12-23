# Koch shapes and zoom

Built against Light Labs main 615ac0a. This ZIP replaces web/koch.html, web/koch/app.js and web/koch/style.css. It adds this guide. Keep any local edits to those files before extracting. No change to Python, the generated edge table, navigation assets, or server configuration is needed.

## Ubuntu WSL

After extraction in the repository root, review and preview the changes.

```bash
cd /mnt/c/Users/patri/Projects/stuffAndThings
git status --short
git diff --stat
python3 -B -m unittest discover -s koch -v
python3 -m http.server 8080 --bind 127.0.0.1 --directory web
```

Open http://127.0.0.1:8080/koch.html and press Ctrl+C in the terminal when finished.

1. Start at iteration zero. Choose each shape and check the initial segment counts. Triangle has 3, square 4, pentagon 5, hexagon 6, octagon 8, five-point star 10 and open curve 1.
2. Try the star at divisor 3.00 and iteration 6. Expect 40,960 segments. Play the construction to watch each stage. Change the divisor to 2.50 for shorter peaks.
3. Point at a peak and scroll up or double-click. Drag to reposition. On a touchscreen, pinch on the preview and drag with one finger. Scroll the page outside the canvas. With the canvas focused, use +, minus, the arrow keys and 0.
4. Export a zoomed detail as PNG or SVG. Both show the current framing. PNG is 2048 × 2048. SVG keeps the full vector path clipped to the current view. Fit restores the whole shape. Reset restores all defaults.
5. Check View source and the navigation menu.

Zoom is limited to 32×. It redraws the same finite geometry with constant on-screen line thickness. At low iteration counts a magnified edge may be straight. Zooming into the blank center can move the outline offscreen. Fit restores it.

## Commit and deploy in Ubuntu WSL

```bash
git add -- web/koch.html web/koch/app.js web/koch/style.css koch/SHAPES.md
git diff --cached --stat
git diff --cached --check
git commit -m "Add Koch starting shapes, interactive zoom and viewport exports"
git push
ansible-playbook -i deploy/ansible/inventory.ini deploy/ansible/deploy.yml
curl -fsS https://lightlabs.online/koch.html | grep -F 'id="shape"'
```

Hard-refresh the production page with Ctrl+Shift+R if Chrome still displays the previous layout.
