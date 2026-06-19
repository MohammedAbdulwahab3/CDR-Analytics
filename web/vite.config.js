import { defineConfig } from "vite";
import react from "@vitejs/plugin-react";

// In dev, proxy /api -> the Go API so the frontend can use same-origin paths.
export default defineConfig({
  plugins: [react()],
  build: {
    chunkSizeWarningLimit: 700,
    rollupOptions: {
      output: {
        // Split heavy visualisation libs into their own cached vendor chunks so
        // the Overview dashboard doesn't pay for the map / force-graph upfront.
        manualChunks: {
          charts: ["recharts"],
          map: ["leaflet", "react-leaflet"],
          graph: ["react-force-graph-2d"],
          query: ["@tanstack/react-query"],
        },
      },
    },
  },
  server: {
    host: true,
    port: 5173,
    proxy: {
      "/api": {
        target: process.env.VITE_API_TARGET || "http://localhost:8080",
        changeOrigin: true,
        rewrite: (p) => p.replace(/^\/api/, ""),
      },
    },
  },
});
