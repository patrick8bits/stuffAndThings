# Light Labs — QR Code Generator

This add-on introduces a third portfolio page at **/qr.html**. The TypeScript
source lives in a separate npm project; Vite compiles it to the existing Go
service's static web directory. No new backend, Docker container, API, NGINX
location or Ansible playbook is required if the Go service already serves
the full `web/` directory.

## 1. Install into the local repository

From PowerShell:

```powershell
Set-Location C:\Users\patri\Projects\stuffAndThings
git status --short
```

Commit or stash unrelated local work before integrating. Extract
`Light_Labs_QR_Generator.zip` directly into this repository root, not into
another nested directory. The archive contains these additions:

- `qr-widget/` — TypeScript source, Vite config, locked dependencies, Vitest tests, and build/integration scripts
- `web/qr.html` and `web/qr-assets/` — already compiled static page, JS, CSS and third-party notices
- `.github/workflows/qr-widget.yml` — independent CI workflow
- `docs/QR_WIDGET.md` and this guide.

No existing homepage, Go page, chess page, NGINX configuration or deployment
file is overwritten by extraction. The build owns only `web/qr.html` and
`web/qr-assets/`; don't put unrelated files in that assets folder.

## 2. Install Node.js dependencies and test

Use Node.js **24 LTS** (the CI workflow uses Node 24). Verify that Node and npm
are available; the package will not work on substantially older Node versions.

```powershell
node --version
npm --version
Set-Location qr-widget
npm ci
npm run typecheck
npm test
npm run build
```

`npm ci` uses the committed `package-lock.json`. `npm run build` checks types,
builds in `qr-widget/dist/`, then copies the static output to
`../web/qr.html` and `../web/qr-assets/`. Neither Node nor npm is needed by
the deployed widget at runtime.

For a standalone dev preview:

```powershell
npm run dev
```

Open the Vite address printed in the terminal, normally
http://localhost:5173/qr.html. Vite serves just this widget in dev mode;
the other Light Labs pages are available when running the existing Go server.
Stop Vite using Ctrl+C.

## 3. Add the homepage card and navigation

From `qr-widget/`, run:

```powershell
npm run integrate -- --dry-run
npm run integrate
Set-Location ..
git diff -- web/index.html web/go.html web/chess.html
```

The integration script recognizes the December 2026 Light Labs layout and
adds the QR navigation item to the three existing pages, plus a third
project card on the homepage. It is idempotent and plans all edits before
writing. If the actual local layout has changed, it may stop with an error
instead of guessing; if so, insert a link to `/qr.html` next to the Python
Chess navigation link and add a third homepage card manually. See
`docs/QR_WIDGET.md` for the manual snippet.

## 4. Validate with the existing Go application

From the repository root:

```powershell
go test ./...
go run ./cmd/server
```

Open the server address/port shown by your Go application and navigate to
`/qr.html`. Confirm the homepage project card and header link, and test the
Go and Python navigation (the chess API requires its existing service).
Scan the preview and an exported PNG with a phone. Test SVG, colors,
different sizes, blank/invalid URLs and copy to clipboard. Copying requires
a supported browser and HTTPS or localhost; downloads work without it.

## 5. Commit and deploy

Commit source, lockfile and compiled assets together. Do not commit
`qr-widget/node_modules/` or `qr-widget/dist/`.

```powershell
git add qr-widget web/qr.html web/qr-assets web/index.html web/go.html web/chess.html .github/workflows/qr-widget.yml docs/QR_WIDGET.md START_HERE_QR.md
git diff --cached --stat
git commit -m "Add TypeScript QR code generator portfolio widget"
git push
```

The independent QR CI workflow installs locked dependencies, type-checks,
runs tests, builds, and checks that the generated web assets are committed.
If CI reports a stale build, run `npm ci` and `npm run build` again (Node 24),
commit all changes under `web/qr.html` and `web/qr-assets/`, then push.

After your usual CI checks have passed, deploy the existing Go web service
using the known Ansible command from WSL (from the repository root):

```bash
ansible-playbook -i deploy/ansible/inventory.ini deploy/ansible/deploy.yml
```

This assumes the existing Dockerfile/deployment includes the full
`web/` directory, as when the Go portfolio was built. Confirm it before
deploying; you shouldn't need to change HTTPS or run the chess playbook.
Then open https://lightlabs.online/qr.html and check that the page and its
assets load. The live VPS was not accessed or modified when creating this bundle.
