import { defineConfig } from "vite";
import { resolve } from "node:path";

export default defineConfig({
  base: "/",
  build: {
    outDir: "dist",
    assetsDir: "qr-assets",
    rollupOptions: {
      input: resolve(import.meta.dirname, "qr.html"),
    },
  },
});
