import { defineConfig } from "vite";
import react from "@vitejs/plugin-react";

// In development the Go server runs on :8080 (go run . ) and Vite proxies
// /api to it, so cookies stay same-origin.
export default defineConfig({
  plugins: [react()],
  server: {
    port: 5173,
    proxy: { "/api": { target: "http://127.0.0.1:8080", changeOrigin: true } },
  },
  // Mantine + Recharts are big; the chart code is only loaded on the dashboard.
  build: { outDir: "dist", emptyOutDir: true, chunkSizeWarningLimit: 800 },
});
