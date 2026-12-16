import vue from '@vitejs/plugin-vue'
import { defineConfig } from 'vite'

export default defineConfig({
  plugins: [vue()],
  // `npm run dev` borrows the API from a running `docker compose up`.
  server: { proxy: { '/api': 'http://localhost:8080' } },
})
