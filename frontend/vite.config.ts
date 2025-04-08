import { defineConfig } from 'vite'
import { sveltekit } from '@sveltejs/kit/vite'
import { resolve } from 'path'

// https://vitejs.dev/config/
export default defineConfig({
  plugins: [sveltekit()],
  server: {
    host: '0.0.0.0',
    port: 5173,
    fs: {
      allow: ['..']
    }
  },
  resolve: {
    alias: {
      '@skeletonlabs/skeleton': resolve(__dirname, 'node_modules/@skeletonlabs/skeleton')
    }
  },
  optimizeDeps: {
    include: ['@skeletonlabs/skeleton'],
    exclude: ['@sveltejs/kit']
  },
  ssr: {
    noExternal: ['@skeletonlabs/skeleton']
  },
  build: {
    outDir: 'dist',
    emptyOutDir: true
  }
})
