import { defineConfig } from 'vite'
import { sveltekit } from '@sveltejs/kit/vite'
import { resolve } from 'path'

// https://vitejs.dev/config/
export default defineConfig({
  plugins: [sveltekit()],
  server: {
    host: '0.0.0.0',
    port: 5173,
    proxy: {
      '/api': {
        target: 'http://localhost:8081',
        changeOrigin: true
      }
    }
  },
  resolve: {
    alias: {
      '@skeletonlabs/skeleton': resolve(__dirname, 'node_modules/@skeletonlabs/skeleton')
    }
  },
  optimizeDeps: {
    include: ['@skeletonlabs/skeleton']
  },
  ssr: {
    noExternal: ['@skeletonlabs/skeleton']
  }
})
