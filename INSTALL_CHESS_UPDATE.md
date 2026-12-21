# Light Labs — Python Chess Homepage + Source Comments Update

This is an **overlay** for your existing local `stuffAndThings` repository,
not a complete project replacement. It contains four replacement project files
plus this instruction document:

- `web/index.html` — full Light Labs homepage, including the Go Portfolio tile
  and the Python Chess Engine tile immediately beneath it. The Chess link
  goes to `/chess.html`.
- `web/css/lightlabs-chess-addon.css` — styling for the second homepage tile.
- `chess_service/app.py` — expanded interview-friendly API comments/docstrings.
- `chess_service/engine.py` — expanded interview-friendly chess AI commentary.

All Python executable logic is unchanged (AST-checked after stripping docstrings).
The Python viewer in `chess.html` serves these two source files via
`/api/chess/source?module=engine` and `?module=api`.

## Before installing

From the repository root, commit or back up any local modifications.
Extract this ZIP into `C:\Users\patri\Projects\stuffAndThings` preserving paths,
allowing replacement of the **four listed files only**. If you made custom
changes to your homepage since the previous Light Labs design, review
`web/index.html` before overwriting it.

## Local preview

In WSL in the project root, with Docker Desktop running:

```bash
docker compose -f docker-compose.chess.yml up --build
```

Check `http://localhost:8080/`: both large tiles appear, the second opens
`http://localhost:8080/chess.html`, and the chess page's two expandable
Python source panels show the new comments. Try a legal move.
Press Ctrl+C after testing.

## Deploy to the existing VPS (after local testing)

If your SSH key is not loaded into the current WSL session:

```bash
eval "$(ssh-agent -s)" && ssh-add ~/.ssh/id_ed25519
```

Go application owns the static homepage; rebuild it first, then rebuild
Python so the source viewer serves the new comments:

```bash
ansible-playbook -i deploy/ansible/inventory.ini deploy/ansible/deploy.yml
ansible-playbook -i deploy/ansible/inventory.ini deploy/ansible/chess.yml
```

Verify:

```bash
curl -I https://lightlabs.online/
curl -I https://lightlabs.online/chess.html
curl -fsS https://lightlabs.online/api/chess/health
curl -fsS 'https://lightlabs.online/api/chess/source?module=engine' | head -n 25
```

If the chess site loads but comments do not appear, ensure the second
Ansible command rebuilt/restarted `lightlabs-chess` and refresh the browser.

## Git commit and push *after* production verification

```bash
git status
git diff --check
git add web/index.html web/css/lightlabs-chess-addon.css chess_service/app.py chess_service/engine.py
# IMPORTANT: the new chess feature may have other new/untracked files from
# today's earlier package; inspect git status and stage the rest separately.
# Do not stage deploy/ansible/inventory.ini, private keys, or credentials.
git diff --cached --check
git commit -m "Add Python chess project and document chess engine"
git push origin main
```

To include **all** chess files added today, stage the additional intended
`chess_service/`, `web/chess.html`, `web/js/chess.js`, `web/css/chess.css`,
`docker-compose.chess.yml`, `deploy/ansible/chess.yml`, `.github/workflows/chess.yml`,
`deploy/local/nginx.conf`, and any intentional navigation changes after
reviewing `git status`. Never commit secret keys or host-specific inventories.

The source viewers expose the actual Python source. The Python service must be
rebuilt/restarted to serve new comments; the Go app must be rebuilt to publish
new homepage HTML.
