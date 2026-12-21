# QR widget architecture

## Technology and scope

The standalone QR generator accepts HTTP(S) website URLs. The `qrcode`
dependency handles standards-based symbol construction and Reed–Solomon
error correction, while our TypeScript application handles URL validation,
the matrix-to-pixel/vector rendering, interface state, exports, and testing.
The URL is never fetched, redirected to, or transmitted to an API by this
widget. It is encoded locally. The user can see the actual normalized URL.
There is no analytics, account, or QR service backend. The page pre-fills
the Light Labs URL as an example.

## Files

| Path | Purpose |
| --- | --- |
| qr-widget/qr.html | Accessible form and preview structure |
| qr-widget/src/main.ts | DOM interactions, validation, rendering and download/copy handlers |
| qr-widget/src/qr.ts | Pure URL, contrast, encoding, geometry and SVG helpers; Canvas rendering |
| qr-widget/src/style.css | Responsive Light Labs-inspired styling |
| qr-widget/tests/qr.test.ts | URL, options, matrix, SVG, capacity and independent decode tests |
| qr-widget/scripts/publish.mjs | Copies bundled HTML/assets into the Go static web root |
| qr-widget/scripts/integrate.mjs | Adds project-card and navigation links without overwriting other page content |
| qr-widget/package-lock.json | Exact dependency resolution |
| .github/workflows/qr-widget.yml | CI typecheck, tests, build and committed asset check |
| web/qr.html, web/qr-assets/ | Deployable generated files |

## Rendering

The encoding library returns a square module matrix. PNG rendering uses
integer-width dark module runs on Canvas with at least a four-module quiet
zone; leftover pixels are centered as extra padding. SVG uses the same
matrix and a four-module vector quiet zone. The image size setting controls
PNG output dimensions and the SVG intrinsic width and height. A minimum
luminance contrast ratio of 4.5:1 and dark modules on a lighter background
are conservative guardrails, not guarantees of scanner compatibility.
Very dense codes should use larger outputs. Always scan-test printed or
custom-colored codes. Error correction percentages are approximate
recoverable codeword proportions, not a guarantee of area that can be obscured.

Input supports explicit HTTP(S) addresses, including localhost, IPv4 and
IPv6 when a scheme is supplied, or bare domain names with optional port.
Bare names are normalized to HTTPS. Non-HTTP schemes, credentials, invalid
characters and excessively long addresses are rejected. A valid URL can
still point to an unsafe or nonexistent destination: the generator does
not verify or endorse its content.

## Manual navigation integration (only if the script cannot match your markup)

In each existing site's navigation (homepage, Go, Python chess), insert:

```html
<a href="/qr.html">QR Generator</a>
```

Add a homepage card after the existing Python Chess card, inside the same
featured-projects section. This minimal card uses the prior Light Labs styles:

```html
<a class="ll-feature" href="/qr.html">
  <div class="ll-feature-copy">
    <h3>TypeScript QR Code <span>Generator</span></h3>
    <p>Generate and customize QR codes locally, with PNG and SVG exports.</p>
    <span class="ll-cta">Generate a QR code ↗</span>
  </div>
</a>
```

If the source repository uses a branch other than main, update the GitHub
source link in `qr-widget/qr.html` and rebuild.

## Tests performed for delivery

- TypeScript strict type check and Vite production build.
- 30 Vitest cases, including an independent jsQR decode at all four error
  correction levels.
- Local Chromium smoke test: initial code, valid/invalid inputs, live controls,
  PNG and SVG download, exported PNG dimensions, clipboard PNG, reset/clear,
  mobile viewport width and JavaScript errors.
- Desktop and mobile visual inspection.
- Integration script dry-run, apply and repeat against archived Light Labs
  homepage/Go/chess markup.

The existing Go container, original local working tree, actual VPS/NGINX,
and GitHub Actions account were not accessible for an end-to-end deployment.
The changes are packaged for review and local application.

## Maintenance

After editing TypeScript, HTML or CSS, use `npm run typecheck`, `npm test`,
and `npm run build` from `qr-widget/`. Commit generated assets along with
sources, so your existing Docker build can remain Go-only. The bundle
includes the runtime third-party license notices.
