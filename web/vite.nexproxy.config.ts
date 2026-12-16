import { defineConfig } from 'vite'
import vue from '@vitejs/plugin-vue'
import { resolve } from 'path'

export default defineConfig({
  plugins: [vue()],
  base: './',
  build: {
    outDir: 'dist-nexproxy',
    emptyOutDir: true,
    rollupOptions: {
      input: resolve(__dirname, 'nexproxy.html'),
    },
  },
})
