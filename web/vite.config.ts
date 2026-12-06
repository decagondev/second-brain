/// <reference types="vitest" />
import { defineConfig } from "vite";
import react from "@vitejs/plugin-react";

// The cell serves dist/ at / (sb-ask(3), The web UI). In development, /v1 is proxied to
// a local cell.
export default defineConfig({
  plugins: [react()],
  build: { outDir: "dist", sourcemap: false, assetsInlineLimit: 0 },
  // make local-web (SB-9206): sign-in and every API call go to make local's cell.
  server: {
    // Help bundles the release's manual (SB-9405), which lives beside web/.
    fs: { allow: [".."] },
    proxy: {
      "/v1": "http://localhost:8080",
      "/login": "http://localhost:8080",
      "/logout": "http://localhost:8080",
    },
  },
  // css: the print test reads styles.css as text (SB-2402).
  test: { environment: "jsdom", globals: true, css: true },
});
