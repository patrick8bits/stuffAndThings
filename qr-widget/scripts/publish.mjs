/** Publish only the widget's own static assets into the Go server's web root. */
import { cp, mkdir, rm, copyFile, access, readFile, writeFile } from "node:fs/promises";
import { resolve } from "node:path";

const project = resolve(import.meta.dirname, "..");
const dist = resolve(project, "dist");
const web = resolve(project, "..", "web");
await access(resolve(dist, "qr.html"));
await access(resolve(dist, "qr-assets"));
await mkdir(web, { recursive: true });
// qr-assets belongs solely to this widget: clear obsolete hashed bundles on rebuild.
await rm(resolve(web, "qr-assets"), { recursive: true, force: true });
await cp(resolve(dist, "qr-assets"), resolve(web, "qr-assets"), { recursive: true });
await copyFile(resolve(dist, "qr.html"), resolve(web, "qr.html"));
// Retain the notices for the permissively licensed code bundled by Vite.
const qrcodeLicense = await readFile(resolve(project, "node_modules/qrcode/license"), "utf8");
const dijkstraLicense = await readFile(resolve(project, "node_modules/dijkstrajs/LICENSE.md"), "utf8");
await writeFile(resolve(web, "qr-assets/THIRD_PARTY_NOTICES.txt"),
  "qrcode — MIT license\nAdditional upstream QR implementation copyright: Kazuhiko Arase (2009), Ryan Day (2011).\n\n" +
  qrcodeLicense.trim() + "\n\ndijkstrajs — MIT license\n\n" + dijkstraLicense.trim() + "\n");
console.log("Published web/qr.html and web/qr-assets/");
