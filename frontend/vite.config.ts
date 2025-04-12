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
      allow: ['..', '../wailsjs']
    }
  },
  resolve: {
    alias: {
      '@skeletonlabs/skeleton': resolve(__dirname, 'node_modules/@skeletonlabs/skeleton'),
      '@wailsjs/go': resolve(__dirname, 'wailsjs/go'),
      '@wailsjs/runtime': resolve(__dirname, 'wailsjs/runtime')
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
    emptyOutDir: true,
    rollupOptions: {
      output: {
        manualChunks: undefined
      }
    }
  },
  base: process.env.NODE_ENV === 'production' ? './' : '/',
  publicDir: 'dist'
})
