import { svelte } from '@sveltejs/vite-plugin-svelte'
import { defineConfig } from 'vite'

export default defineConfig({
  plugins: [svelte()],
  server: {
    // On Dev, send API calls to the Go server.
    proxy: {
      '/api': 'http://127.0.0.1:8080',
    },
  },
})