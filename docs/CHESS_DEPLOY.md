# Light Labs — Python chess add-on

This package is an overlay on the existing `stuffAndThings` repository. **It
adds a Python service; it does not replace the Go application.** All files are
relative to the existing repository root.

## What is included

- `chess_service/`: Python chess API, commented engine, tests, Dockerfile.
- `web/chess.html`, `web/js/chess.js`, `web/css/chess.css`: chess interface.
- `web/index.html`, `web/go.html`: Light Labs homepage/portfolio navigation;
  based on the site's previously supplied Light Labs redesign.
- `web/css/lightlabs-chess-addon.css`: styles for the second homepage tile.
- `docker-compose.chess.yml`, `deploy/local/nginx.conf`: full local preview.
- `deploy/ansible/chess.yml`: VPS deployment of the Python container and
  one NGINX reverse-proxy location (preserves the existing HTTPS certificate).

## Prerequisites

The existing project already runs under Docker and can deploy Go via
`deploy/ansible/deploy.yml`. The VPS domain is `lightlabs.online` and the NGINX
site file is `/etc/nginx/sites-available/stuff-and-things`. SSH-agent access
is already configured for Ansible. The existing NGINX site includes the
`portfolio` rate-limit zone from the original Go deployment.

**Before applying**: Commit or back up any local changes. Extract the ZIP
into `C:\Users\patri\Projects\stuffAndThings` keeping folder paths.
Review changes to `web/index.html` and `web/go.html` if you've edited those
since the prior Light Labs redesign; the overlay replaces these files.

## Local preview (Windows Docker Desktop)

In PowerShell or WSL from the repository root, stop anything using port 8080:

```bash
docker compose -f docker-compose.chess.yml up --build
```

Open `http://localhost:8080/chess.html` and test:
- Start a game, select a white piece, play legal moves.
- Try all three difficulty levels, undo, reset, and source viewers.
- Visit the root homepage to see the second Python Chess tile.
- Visit `http://localhost:8080/api/chess/health` for `{"status":"ok"}`.

Press Ctrl+C to stop Compose. If necessary:
`docker compose -f docker-compose.chess.yml down`.

## Python tests

The Python package `chess==1.11.2` is declared in
`chess_service/requirements.txt`. You can run tests inside a temporary image:

```bash
docker build -t lightlabs-chess:test ./chess_service
```

For the Python tests on your workstation, create a venv and install requirements:

```bash
cd chess_service
python3 -m venv .venv
. .venv/bin/activate
pip install -r requirements.txt
python -m unittest discover -s tests -v
```

A new `.github/workflows/chess.yml` workflow runs the Python tests and Docker
build on GitHub Actions. It supplements rather than replaces the existing Go CI.

## Production deployment

1. Apply this overlay to the LOCAL repository; DO NOT manually edit the VPS.
2. Test the local Compose environment. Check `git diff` and commit the changes.
3. From your usual WSL terminal in the repository root, unlock your SSH key if
   Ansible needs it:

   ```bash
   eval "$(ssh-agent -s)" && ssh-add ~/.ssh/id_ed25519
   ```

4. Rebuild the **Go** container with the new static pages:

   ```bash
   ansible-playbook -i deploy/ansible/inventory.ini deploy/ansible/deploy.yml
   ```

5. Deploy the **Python** chess container and its NGINX route:

   ```bash
   ansible-playbook -i deploy/ansible/inventory.ini deploy/ansible/chess.yml
   ```

6. Verify:

   ```bash
   curl -I https://lightlabs.online/chess.html
   curl https://lightlabs.online/api/chess/health
   ```

### Why two containers?

NGINX continues routing the existing Go portfolio to the Go container.
The new `/api/chess/` path goes to a separate Python container bound only
to `127.0.0.1:8001` on the VPS. No new public firewall ports are needed.
The Python engine limits the number and CPU cost of simultaneous requests.

### Third-party license note

The `chess` dependency is distributed under GPL-3.0-or-later. Its license
and any redistribution/compliance obligations should be reviewed before
publishing a Docker image or distributing the Python application. The AI
search and evaluation in `engine.py` are original code for this project.

### Limitations / intentional simplicity

- Human plays White, Python plays Black.
- Evaluation is based on material, centralization, and limited king safety.
- AI strengths are intentionally modest (up to depth 3 with resource limits).
- Each request carries the game history. This keeps the API stateless, but
  it is not a multiplayer service or persistent user-account system.
- The server enforces normal chess legality through the `chess` dependency.
- The source viewer exposes the app/engine source, not private server files.

## Troubleshooting

- If the new webpage loads but a move says the service is unavailable,
  `GET /api/chess/health` should be your first check.
- On the VPS, inspect `docker logs lightlabs-chess`.
- For NGINX, run `nginx -t` and inspect
  `/etc/nginx/sites-available/stuff-and-things`.
- This deployment playbook keeps an NGINX backup in
  `/root/stuff-and-things.pre-chess.nginx.backup` and restores it if the
  configuration fails validation.
- The old Ansible `deploy.yml` protects your Certbot config, so subsequent
  Go deployments should preserve the added chess NGINX route.
