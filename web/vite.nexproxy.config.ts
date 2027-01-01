import { defineConfig } from 'vite'
import vue from '@vitejs/plugin-vue'
import { vendorChunk } from './vite.chunks'
import { resolve } from 'path'

export default defineConfig({
  plugins: [vue()],
  base: './',
  build: {
    outDir: 'dist-nexproxy',
    emptyOutDir: true,
    rollupOptions: {
      output: { manualChunks: vendorChunk, onlyExplicitManualChunks: true },
      input: resolve(__dirname, 'nexproxy.html'),
    },
  },
})
