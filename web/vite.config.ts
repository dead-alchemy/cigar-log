import react from '@vitejs/plugin-react'
import { defineConfig } from 'vite'

export default defineConfig({
  plugins: [react()],
  server: {
    // In development, Vite serves the page and passes API calls to Go.
    proxy: { '/api': 'http://localhost:8080' },
  },
})
