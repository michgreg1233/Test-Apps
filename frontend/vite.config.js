import react from '@vitejs/plugin-react'
import { defineConfig } from 'vite'

// Base path. Untuk GitHub Pages diisi VITE_BASE=/Test-Apps/ (lihat .github/workflows/pages.yml). Lokal tetap '/'.
// Saat development, permintaan /api diteruskan ke backend Go di port 8080.
export default defineConfig({
  base: process.env.VITE_BASE || '/',
  plugins: [react()],
  server: {
    proxy: {
      '/api': 'http://localhost:8080',
    },
  },
})
