import { describe, expect, it } from "vitest";
import jsQR from "jsqr";
import { contrastRatio, createMatrix, DEFAULT_OPTIONS, geometry, moduleRuns,
  normalizeUrl, QUIET_ZONE, toSvg, validateOptions, type QrOptions } from "../src/qr";

describe("URL normalization", () => {
  it.each([
    ["lightlabs.online", "https://lightlabs.online/"],
    ["  https://example.com/path?q=a#top  ", "https://example.com/path?q=a#top"],
    ["http://example.com:8080", "http://example.com:8080/"],
    ["example.com:8443/test", "https://example.com:8443/test"],
    ["https://bücher.de", "https://xn--bcher-kva.de/"],
    ["http://localhost:8000", "http://localhost:8000/"],
  ])("normalizes %s", (value, expected) => expect(normalizeUrl(value)).toBe(expected));

  it.each(["", "  ", "javascript:alert(1)", "file:///etc/passwd", "data:text/html,a",
    "https://user:pass@example.com", "example", "https://example.com/has space",
    "//example.com", "https://", "https://example.com:99999", "https://example.com/\\test",
    "example.com/" + "x".repeat(2100),
  ])("rejects %s", value => expect(() => normalizeUrl(value)).toThrow());
});

describe("configuration", () => {
  it("accepts defaults", () => expect(() => validateOptions(DEFAULT_OPTIONS)).not.toThrow());
  it("rejects similar or inverted colors", () => {
    expect(() => validateOptions({ ...DEFAULT_OPTIONS, foreground: "#eeeeee" })).toThrow();
    expect(() => validateOptions({ ...DEFAULT_OPTIONS, foreground: "#ffffff", background: "#000000" })).toThrow();
  });
  it("returns WCAG-style luminance contrast", () => expect(contrastRatio("#000000", "#ffffff")).toBeCloseTo(21));
  it("rejects malformed colors and options", () => {
    expect(() => validateOptions({ ...DEFAULT_OPTIONS, foreground: "black" })).toThrow();
    expect(() => validateOptions({ ...DEFAULT_OPTIONS, size: 300 })).toThrow();
    expect(() => validateOptions({ ...DEFAULT_OPTIONS, correction: "Z" as QrOptions["correction"] })).toThrow();
  });
});

describe("encoding and rendering", () => {
  const url = normalizeUrl("https://lightlabs.online/go.html?demo=sort");
  it.each(["L", "M", "Q", "H"] as const)("decodes the matrix with correction %s", correction => {
    const options = { ...DEFAULT_OPTIONS, correction };
    const matrix = createMatrix(url, options);
    const { scale, offset } = geometry(matrix, options.size);
    expect(offset).toBeGreaterThanOrEqual(QUIET_ZONE * scale);
    const pixels = new Uint8ClampedArray(options.size * options.size * 4).fill(255);
    for (const run of moduleRuns(matrix)) {
      for (let y = offset + run.y * scale; y < offset + (run.y + 1) * scale; y++) {
        for (let x = offset + run.x * scale; x < offset + (run.x + run.length) * scale; x++) {
          const i = (y * options.size + x) * 4;
          pixels[i] = pixels[i + 1] = pixels[i + 2] = 0;
        }
      }
    }
    expect(jsQR(pixels, options.size, options.size)?.data).toBe(url);
  });
  it("preserves every dark module in the run list", () => {
    const matrix = createMatrix(url, DEFAULT_OPTIONS);
    expect(moduleRuns(matrix).reduce((sum, r) => sum + r.length, 0))
      .toBe(matrix.data.reduce((sum, bit) => sum + bit, 0));
  });
  it("renders standalone SVG with the quiet zone and requested dimensions", () => {
    const matrix = createMatrix(url, DEFAULT_OPTIONS);
    const svg = toSvg(matrix, DEFAULT_OPTIONS);
    expect(svg).toContain('width="512" height="512"');
    expect(svg).toContain(`viewBox="0 0 ${matrix.size + 8} ${matrix.size + 8}"`);
    expect(svg).toContain('fill="#102030"');
    expect(svg).not.toContain(url);
  });
  it("rejects input exceeding QR capacity at high correction", () => {
    const longUrl = "https://example.com/" + "a".repeat(1900);
    expect(() => createMatrix(longUrl, { ...DEFAULT_OPTIONS, correction: "H" })).toThrow(/too long/);
  });
});
