import QRCode from "qrcode";

export type ErrorCorrection = "L" | "M" | "Q" | "H";
export interface QrOptions {
  size: number;
  foreground: string;
  background: string;
  correction: ErrorCorrection;
}
export interface Matrix {
  size: number;
  data: Uint8Array;
}

export const DEFAULT_OPTIONS: QrOptions = {
  size: 512,
  foreground: "#102030",
  background: "#ffffff",
  correction: "M",
};
export const QUIET_ZONE = 4;
export const SIZES = [256, 512, 1024, 2048] as const;
const CORRECTIONS = ["L", "M", "Q", "H"];
const HEX = /^#[0-9a-f]{6}$/i;

/** Accept explicit HTTP(S) or a bare public-style hostname. Never fetch the URL. */
export function normalizeUrl(value: string): string {
  const input = value.trim();
  if (!input) throw new Error("Enter a website URL to get started.");
  if (/\s|[\u0000-\u001f\u007f\\]/u.test(input)) {
    throw new Error("Use a URL without spaces or invalid characters.");
  }
  // Distinguish a bare hostname:port from a URI scheme.
  const explicit = /^[a-z][a-z\d+.-]*:/i.test(input) &&
    !/^[^/:?#]+\.([^/:?#]+):\d+(?:[/?#]|$)/.test(input);
  if (explicit && !/^https?:\/\//i.test(input)) {
    throw new Error("Only http:// and https:// links are supported.");
  }
  if (input.startsWith("//")) throw new Error("Start with https:// or a website address.");
  let url: URL;
  try {
    url = new URL(explicit ? input : "https://" + input);
  } catch {
    throw new Error("Enter a valid website URL, such as https://lightlabs.online.");
  }
  if (url.protocol !== "https:" && url.protocol !== "http:") {
    throw new Error("Only HTTP and HTTPS links are supported.");
  }
  if (url.username || url.password) throw new Error("URLs containing credentials are not supported.");
  if (!explicit && !url.hostname.includes(".")) {
    throw new Error("Enter a full website address, including its domain.");
  }
  // Bound work before rendering; QR capacity also depends on the correction level.
  if (new TextEncoder().encode(url.href).length > 2000) {
    throw new Error("This URL is too long. Try a shorter URL.");
  }
  return url.href;
}

function luminance(hex: string): number {
  if (!HEX.test(hex)) throw new Error("Choose a valid six-digit hex color.");
  const rgb = [1, 3, 5].map(i => parseInt(hex.slice(i, i + 2), 16) / 255)
    .map(v => v <= 0.04045 ? v / 12.92 : ((v + 0.055) / 1.055) ** 2.4);
  return rgb[0] * .2126 + rgb[1] * .7152 + rgb[2] * .0722;
}

export function contrastRatio(foreground: string, background: string): number {
  const fg = luminance(foreground), bg = luminance(background);
  return (Math.max(fg, bg) + .05) / (Math.min(fg, bg) + .05);
}

export function validateOptions(options: QrOptions): void {
  if (!SIZES.some(size => size === options.size)) throw new Error("Choose an available image size.");
  if (!CORRECTIONS.includes(options.correction)) throw new Error("Choose an error correction level.");
  // Conservative scanability guardrails: preserve dark modules on a lighter background.
  if (luminance(options.foreground) >= luminance(options.background) ||
      contrastRatio(options.foreground, options.background) < 4.5) {
    throw new Error("Choose darker modules and a lighter background with stronger contrast.");
  }
}

/** QR encoding is delegated to a standard library; rendering is independent. */
export function createMatrix(url: string, options: QrOptions): Matrix {
  validateOptions(options);
  try {
    const { modules } = QRCode.create(url, { errorCorrectionLevel: options.correction });
    return { size: modules.size, data: modules.data };
  } catch {
    throw new Error("The URL is too long for this correction level. Try a shorter URL or lower correction.");
  }
}

/** Integer module widths make PNG edges crisp; surplus pixels become extra padding. */
export function geometry(matrix: Matrix, size: number) {
  const cells = matrix.size + QUIET_ZONE * 2;
  const scale = Math.floor(size / cells);
  if (scale < 1) throw new Error("Choose a larger output size.");
  const offset = Math.floor((size - matrix.size * scale) / 2);
  return { scale, offset };
}

/** Combine adjacent dark modules into runs rather than painting each separately. */
export function moduleRuns(matrix: Matrix): { x: number; y: number; length: number }[] {
  const runs: { x: number; y: number; length: number }[] = [];
  for (let y = 0; y < matrix.size; y++) {
    let x = 0;
    while (x < matrix.size) {
      if (!matrix.data[y * matrix.size + x]) { x++; continue; }
      const start = x;
      while (x < matrix.size && matrix.data[y * matrix.size + x]) x++;
      runs.push({ x: start, y, length: x - start });
    }
  }
  return runs;
}

export function drawCanvas(canvas: HTMLCanvasElement, matrix: Matrix, options: QrOptions): void {
  validateOptions(options);
  const { scale, offset } = geometry(matrix, options.size);
  canvas.width = canvas.height = options.size;
  const context = canvas.getContext("2d");
  if (!context) throw new Error("Canvas is not available in this browser.");
  context.fillStyle = options.background;
  context.fillRect(0, 0, options.size, options.size);
  context.fillStyle = options.foreground;
  for (const run of moduleRuns(matrix)) {
    context.fillRect(offset + run.x * scale, offset + run.y * scale, run.length * scale, scale);
  }
}

/** SVG contains only numeric path commands and validated colors, never raw URL text. */
export function toSvg(matrix: Matrix, options: QrOptions): string {
  validateOptions(options);
  const cells = matrix.size + QUIET_ZONE * 2;
  const path = moduleRuns(matrix).map(({ x, y, length }) =>
    `M${x + QUIET_ZONE} ${y + QUIET_ZONE}h${length}v1h-${length}z`).join("");
  return `<svg xmlns="http://www.w3.org/2000/svg" width="${options.size}" height="${options.size}" viewBox="0 0 ${cells} ${cells}" shape-rendering="crispEdges"><rect width="${cells}" height="${cells}" fill="${options.background}"/><path d="${path}" fill="${options.foreground}"/></svg>`;
}
