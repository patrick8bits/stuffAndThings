import { createMatrix, DEFAULT_OPTIONS, drawCanvas, geometry, normalizeUrl, toSvg,
  type ErrorCorrection, type Matrix, type QrOptions } from "./qr";

function element<T extends HTMLElement>(id: string): T {
  const found = document.getElementById(id);
  if (!found) throw new Error(`Missing required element: ${id}`);
  return found as T;
}

const form = element<HTMLFormElement>("qr-form");
const url = element<HTMLInputElement>("url");
const foreground = element<HTMLInputElement>("foreground");
const background = element<HTMLInputElement>("background");
const size = element<HTMLSelectElement>("size");
const correction = element<HTMLSelectElement>("correction");
const canvas = element<HTMLCanvasElement>("qr-canvas");
const feedback = element<HTMLElement>("feedback");
const status = element<HTMLElement>("preview-status");
const empty = element<HTMLElement>("empty");
const encoded = element<HTMLOutputElement>("encoded-url");
const png = element<HTMLButtonElement>("png");
const svg = element<HTMLButtonElement>("svg");
const copy = element<HTMLButtonElement>("copy");
const metricSize = element<HTMLElement>("metric-size");
const metricMatrix = element<HTMLElement>("metric-matrix");
const metricLevel = element<HTMLElement>("metric-level");
const foregroundValue = element<HTMLOutputElement>("foreground-value");
const backgroundValue = element<HTMLOutputElement>("background-value");

let current: { matrix: Matrix; options: QrOptions } | undefined;
const canCopy = !!(window.isSecureContext && typeof navigator.clipboard?.write === "function" &&
  typeof ClipboardItem !== "undefined");
const levels: Record<ErrorCorrection, string> = {
  L: "Low", M: "Medium", Q: "Quartile", H: "High",
};
if (!canCopy) copy.title = "Copying images requires a compatible browser and HTTPS (or localhost).";

function message(text: string, isError = false) {
  feedback.textContent = text;
  feedback.classList.toggle("error", isError);
}

function disablePreview(reason: string) {
  current = undefined;
  png.disabled = svg.disabled = copy.disabled = true;
  canvas.hidden = true;
  empty.hidden = false;
  encoded.value = "—";
  metricSize.textContent = metricMatrix.textContent = metricLevel.textContent = "—";
  status.textContent = "Waiting";
  status.classList.remove("ready");
  message(reason, !!url.value.trim());
}

function render() {
  foregroundValue.value = foreground.value.toUpperCase();
  backgroundValue.value = background.value.toUpperCase();
  let normalized: string;
  try {
    normalized = normalizeUrl(url.value);
    url.removeAttribute("aria-invalid");
  } catch (error) {
    if (url.value.trim()) url.setAttribute("aria-invalid", "true");
    else url.removeAttribute("aria-invalid");
    disablePreview((error as Error).message);
    return;
  }
  const options: QrOptions = {
    size: Number(size.value),
    foreground: foreground.value,
    background: background.value,
    correction: correction.value as ErrorCorrection,
  };
  try {
    const matrix = createMatrix(normalized, options);
    drawCanvas(canvas, matrix, options);
    current = { matrix, options };
    canvas.hidden = false;
    empty.hidden = true;
    png.disabled = svg.disabled = false;
    copy.disabled = !canCopy;
    encoded.value = normalized;
    metricSize.textContent = `${options.size} × ${options.size}`;
    metricMatrix.textContent = `${matrix.size} × ${matrix.size}`;
    metricLevel.textContent = levels[options.correction];
    status.textContent = "Ready";
    status.classList.add("ready");
    message(geometry(matrix, options.size).scale < 3
      ? "QR code generated. Use a larger image size for better scanning reliability."
      : "QR code ready to download.");
  } catch (error) {
    disablePreview((error as Error).message);
  }
}

function download(href: string, filename: string) {
  const link = document.createElement("a");
  link.href = href;
  link.download = filename;
  document.body.append(link);
  link.click();
  link.remove();
}

function pngBlob(): Promise<Blob> {
  return new Promise((resolve, reject) => {
    canvas.toBlob(blob => blob ? resolve(blob) : reject(new Error("PNG export failed.")), "image/png");
  });
}

form.addEventListener("submit", event => { event.preventDefault(); render(); });
url.addEventListener("input", render);
for (const control of [foreground, background, size, correction]) {
  control.addEventListener("input", render);
}
element<HTMLButtonElement>("clear").addEventListener("click", () => {
  url.value = "";
  render();
  url.focus();
});
element<HTMLButtonElement>("reset").addEventListener("click", () => {
  url.value = "https://lightlabs.online";
  foreground.value = DEFAULT_OPTIONS.foreground;
  background.value = DEFAULT_OPTIONS.background;
  size.value = String(DEFAULT_OPTIONS.size);
  correction.value = DEFAULT_OPTIONS.correction;
  render();
});
png.addEventListener("click", () => {
  if (!current) return;
  try {
    download(canvas.toDataURL("image/png"), "light-labs-qr.png");
    message("PNG download started.");
  } catch {
    message("PNG export failed. Try a smaller image size.", true);
  }
});
svg.addEventListener("click", () => {
  if (!current) return;
  const blob = new Blob([toSvg(current.matrix, current.options)], { type: "image/svg+xml" });
  const href = URL.createObjectURL(blob);
  download(href, "light-labs-qr.svg");
  window.setTimeout(() => URL.revokeObjectURL(href), 1000);
  message("SVG download started.");
});
copy.addEventListener("click", async () => {
  if (!current || !canCopy) return;
  try {
    // Request the clipboard write while the user gesture is still active.
    await navigator.clipboard.write([new ClipboardItem({ "image/png": pngBlob() })]);
    message("PNG image copied to clipboard.");
  } catch {
    message("Clipboard access was denied or unavailable. Download the PNG instead.", true);
  }
});
render();
