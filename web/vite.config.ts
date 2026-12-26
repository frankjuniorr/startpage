import preact from '@preact/preset-vite'
import { defineConfig } from 'vite'

const api = process.env.STARTPAGE_API_URL ?? 'http://localhost:8080'

export default defineConfig({
  plugins: [preact()],
  define: {
    __VERSION__: JSON.stringify(process.env.VERSION ?? 'dev'),
    __BUILD_DATE__: JSON.stringify(new Date().toISOString()),
  },
  server: { proxy: { '/api': api } },
})
