import { defineConfig } from 'vite'
import react from '@vitejs/plugin-react'

// Vite dev server config.
// - React plugin for JSX/Fast Refresh.
// - Dev server on port 5173.
// - Proxy /api, /ws (websocket) and /uploads to the Go backend on :8080 so the
//   frontend can use relative URLs with no CORS or absolute-URL headaches.
export default defineConfig({
  plugins: [react()],
  server: {
    port: 5173,
    proxy: {
      '/api': {
        target: 'http://localhost:8080',
        changeOrigin: true,
      },
      '/uploads': {
        target: 'http://localhost:8080',
        changeOrigin: true,
      },
      '/ws': {
        target: 'http://localhost:8080',
        ws: true,
        changeOrigin: true,
      },
    },
  },
})
