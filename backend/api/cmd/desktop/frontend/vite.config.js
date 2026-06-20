import { defineConfig } from 'vite'
import react from '@vitejs/plugin-react'

// base './' makes the built asset URLs relative so they resolve inside the Wails
// embedded asset server; outDir 'dist' is the //go:embed all:frontend/dist target.
export default defineConfig({
  plugins: [react()],
  base: './',
  build: { outDir: 'dist', emptyOutDir: true },
})
