import { defineConfig } from 'vite'
import vue from '@vitejs/plugin-vue'
import { vendorChunk } from './vite.chunks'

export default defineConfig({
  plugins: [vue()],
  base: '/',
  build: {
    outDir: 'dist',
    emptyOutDir: true,
    sourcemap: false,
    rollupOptions: {
      output: { manualChunks: vendorChunk, onlyExplicitManualChunks: true },
    },
  },
})
