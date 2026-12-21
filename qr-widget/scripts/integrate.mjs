/** Add the QR link and project card without replacing existing site pages. */
import { readFile, writeFile } from "node:fs/promises";
import { resolve } from "node:path";

const web = resolve(import.meta.dirname, "..", "..", "web");
const dryRun = process.argv.includes("--dry-run");
const card = `      <a class="ll-feature" href="/qr.html" aria-label="Open the TypeScript QR code generator">
        <div class="ll-feature-copy">
          <span class="ll-feature-tag"><span class="ll-tag-dot" aria-hidden="true"></span> BROWSER UTILITY</span>
          <h3>TypeScript QR Code <span>Generator</span></h3>
          <p>Turn a web address into a customizable QR code. Generate locally, adjust colors and error correction, and export PNG or SVG files.</p>
          <div class="ll-chips" aria-label="Featured topics">
            <span>TypeScript</span><span>Canvas</span><span>SVG</span><span>Client-side</span>
          </div>
          <span class="ll-cta">Generate a QR code <span aria-hidden="true">↗</span></span>
        </div>
        <div class="ll-feature-art" aria-hidden="true">
          <div class="ll-code-card">
            <div class="ll-code-dots"><i></i><i></i><i></i></div>
            <div class="ll-code-line"><b>const</b> url = normalizeUrl(input);</div>
            <div class="ll-code-line"><b>const</b> qr = createMatrix(url, options);</div>
            <div class="ll-code-line">drawCanvas(canvas, qr, options);</div>
          </div>
          <div class="ll-art-orb"></div>
        </div>
      </a>`;

// Plan all three changes first so an unexpected page layout cannot cause a partial edit.
const updates = [];
for (const filename of ["index.html", "go.html", "chess.html"]) {
  const path = resolve(web, filename);
  const raw = await readFile(path, "utf8");
  const eol = raw.includes("\r\n") ? "\r\n" : "\n";
  let next = raw;
  const nav = /<nav\b[^>]*>[\s\S]*?<\/nav>/i.exec(next);
  if (!nav) throw new Error(`No navigation found in ${filename}. No files changed.`);
  if (!/href=["']\/qr\.html["']/.test(nav[0])) {
    const chessLink = /<a\b[^>]*href=["']\/chess\.html["'][^>]*>[\s\S]*?<\/a>/i;
    const qrLink = '      <a href="/qr.html">QR Generator</a>';
    const updatedNav = chessLink.test(nav[0])
     ? nav[0].replace(chessLink, match => match + eol + qrLink)
     : nav[0].replace(/<\/nav>/i, match => qrLink + eol + "    " + match);
    next = next.slice(0, nav.index) + updatedNav + next.slice(nav.index + nav[0].length);
  }
  if (filename === "index.html" && !/<a\b[^>]*class=["'][^"']*ll-feature[^"']*["'][^>]*href=["']\/qr\.html["']/i.test(next)) {
    const chessCard = /<a\b[^>]*class=["'][^"']*ll-feature[^"']*["'][^>]*href=["']\/chess\.html["'][^>]*>[\s\S]*?<\/a>/i.exec(next);
    if (!chessCard) throw new Error("Existing homepage chess card not found. No files changed.");
    const end = chessCard.index + chessCard[0].length;
    next = next.slice(0, end) + eol + card.replaceAll("\n", eol) + next.slice(end);
  }
  if (next !== raw) updates.push({ filename, path, next });
}

for (const { filename, path, next } of updates) {
  if (!dryRun) await writeFile(path, next, "utf8");
  console.log(`${dryRun ? "Would update" : "Updated"} web/${filename}`);
}
if (!updates.length) console.log("Navigation and homepage already integrated.");
