# Light Labs chessboard

Extract at the repository root. The installer updates web/chess.html and web/js/chess.js in place, preserving the existing navigation. It references two new assets in web/chess-art/. The shared stylesheet, API, Python engine and deployment configuration stay unchanged.

## Ubuntu WSL

```bash
cd /mnt/c/Users/patri/Projects/stuffAndThings
git status --short
python3 tools/chess-board/install.py
git diff -- web/chess.html web/js/chess.js
git add -- tools/chess-board web/chess-art web/chess.html web/js/chess.js
git diff --cached --stat
git diff --cached --check
git commit -m "Keep chess squares equal and add board themes and SVG pieces"
git push
ansible-playbook -i deploy/ansible/inventory.ini deploy/ansible/deploy.yml
```

Review the staged files before committing. The Go container serves these static files. No chess service restart is needed.

## Verify

Open https://lightlabs.online/chess.html and hard-refresh with Ctrl+Shift+R. Under the board, choose the colors and pieces independently. Studio and Silhouette use original vector artwork. Original uses system chess characters, which vary by device. Preferences are local to the browser. Reloading starts a new game as before.

Select e2, change the theme and play e4. After Black replies, undo. Resize to a phone width. The four empty middle rows should match the occupied rows. In browser developer tools, run the following JavaScript at each width to check for differences larger than browser rounding.

```js
const sizes = Array.from(document.querySelectorAll('#chess-board .chess-square'),
  square => square.getBoundingClientRect()).flatMap(r => [r.width, r.height]);
console.assert(sizes.length === 128 && Math.min(...sizes)>0 &&
  Math.max(...sizes) - Math.min(...sizes) < 0.05, 'Check board sizing', sizes);
```
