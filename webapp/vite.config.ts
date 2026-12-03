import { defineConfig } from 'vite'
import react from '@vitejs/plugin-react'

const target = 'http://127.0.0.1:8080'

export default defineConfig({
  plugins: [react()],
  server: {
    proxy: {
      '/api': target,
      '/healthz': target,
      '/readyz': target,
      '/ws': { target: 'ws://127.0.0.1:8080', ws: true },
    },
  },
})
