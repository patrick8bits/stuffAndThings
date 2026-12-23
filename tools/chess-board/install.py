"""Patch only the chess markup and piece renderer, preserving the current header."""
from pathlib import Path

web = Path(__file__).resolve().parents[2] / 'web'
html = web / 'chess.html'
js = web / 'js/chess.js'
controls = '''<div class="chess-appearance">
          <label>Board color<select id="chess-palette">
            <option value="lagoon">Lagoon</option>
            <option value="walnut">Walnut</option>
            <option value="sage">Sage</option>
            <option value="glacier">Glacier</option>
            <option value="plum">Plum</option>
            <option value="original">Original</option>
          </select></label>
          <label>Pieces<select id="chess-set">
            <option value="studio">Studio</option>
            <option value="ink">Silhouette</option>
            <option value="symbols">Original</option>
          </select></label>
        </div>'''
assets = '''<link rel="stylesheet" href="/chess-art/board.css?v=1">
  <script defer src="/chess-art/pieces.js?v=1"></script>
  <script defer src="/js/chess.js?v=2"></script>'''
for name in ('board.css','pieces.js'):
    if not (web/'chess-art'/name).is_file():
        raise SystemExit("Extract the whole archive first.")
pending = {}
for path, changes in [
    (html, [('<script defer src="/js/chess.js?v=1"></script>', assets),
            ('<p class="chess-guide">',controls+'\n        <p class="chess-guide">')]),
    (js, [('token.textContent = PIECES[piece];',
           'if (typeof chessArtwork === "undefined") token.textContent = PIECES[piece];\n        else chessArtwork.token(token, piece, PIECES[piece]);')])
]:
    raw = path.read_bytes()
    nl = '\r\n' if b'\r\n' in raw else '\n'
    text = raw.decode().replace('\r\n','\n')
    for before, after in changes:
        if text.count(after) == 1:
            continue
        if text.count(before) != 1 or after in text:
            raise SystemExit(f"Unexpected layout in {path}. No edits made.")
        text = text.replace(before,after)
    result = text.replace('\n',nl).encode()
    if result != raw:
        pending[path] = result
for path, data in pending.items():
    path.write_bytes(data)
    print("Updated",path)
print("Chessboard appearance installed.")
