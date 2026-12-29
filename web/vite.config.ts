import vue from "@vitejs/plugin-vue";
import { defineConfig } from "vite";
import licenses from "./scripts/licenses.mjs";

export default defineConfig({
  plugins: [vue(), licenses()],
  server: {
    host: "127.0.0.1",
    // "make dev" sets DIFFGRIP_API.
    // Keep the Host header, because the server compares it with Origin.
    proxy: { "/api": { target: process.env.DIFFGRIP_API ?? "http://127.0.0.1:9994", changeOrigin: false } },
  },
});
