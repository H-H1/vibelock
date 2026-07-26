import { defineConfig } from 'vite'
import vue from '@vitejs/plugin-vue'
import { resolve, join } from 'path'
import { copyFileSync, mkdirSync, existsSync, readdirSync, createReadStream, statSync } from 'fs'

function copyDir(src, dest) {
  if (!existsSync(dest)) mkdirSync(dest, { recursive: true })
  const entries = readdirSync(src, { withFileTypes: true })
  for (const entry of entries) {
    const srcPath = join(src, entry.name)
    const destPath = join(dest, entry.name)
    if (entry.isDirectory()) {
      copyDir(srcPath, destPath)
    } else {
      copyFileSync(srcPath, destPath)
    }
  }
}

const MIME_TYPES = {
  '.png': 'image/png',
  '.jpg': 'image/jpeg',
  '.jpeg': 'image/jpeg',
  '.svg': 'image/svg+xml',
  '.gif': 'image/gif',
  '.ico': 'image/x-icon',
  '.css': 'text/css',
  '.js': 'application/javascript',
  '.json': 'application/json',
  '.html': 'text/html',
  '.woff': 'font/woff',
  '.woff2': 'font/woff2',
  '.ttf': 'font/ttf',
  '.eot': 'application/vnd.ms-fontobject',
}

export default defineConfig({
  plugins: [
    vue(),
    {
      name: 'serve-shared-assets',
      configureServer(server) {
        const sharedDir = resolve(__dirname, '..', 'shared')
        if (!existsSync(sharedDir)) return
        server.middlewares.use('/shared', (req, res, next) => {
          const filePath = join(sharedDir, req.url)
          try {
            const stat = statSync(filePath)
            if (stat.isFile()) {
              const ext = filePath.substring(filePath.lastIndexOf('.')).toLowerCase()
              res.setHeader('Content-Type', MIME_TYPES[ext] || 'application/octet-stream')
              createReadStream(filePath).pipe(res)
            } else {
              next()
            }
          } catch {
            next()
          }
        })
      }
    },
    {
      name: 'serve-website-html',
      configureServer(server) {
        server.middlewares.use((req, res, next) => {
          // SPA 回退：所有非静态资源请求都返回 website-index.html
          const url = req.url.split('?')[0]
          if (url === '/' || url === '/index.html' || (!url.includes('.') && !url.startsWith('/@') && !url.startsWith('/node_modules') && !url.startsWith('/shared'))) {
            req.url = '/website-index.html'
          }
          next()
        })
      }
    },
    {
      name: 'copy-shared-assets',
      closeBundle() {
        const sharedSrc = resolve(__dirname, '..', 'shared')
        const sharedDest = resolve(__dirname, 'dist/website/shared')
        if (existsSync(sharedSrc)) {
          copyDir(sharedSrc, sharedDest)
        }
      }
    }
  ],
  resolve: {
    alias: {
      '@': resolve(__dirname, 'src'),
      '@website': resolve(__dirname, 'src/website')
    }
  },
  root: resolve(__dirname),
  build: {
    outDir: 'dist/website',
    emptyOutDir: true,
    rollupOptions: {
      input: {
        main: resolve(__dirname, 'website-index.html')
      },
      external: [/^\/shared\//]
    }
  },
  optimizeDeps: {
    exclude: ['@dcloudio/uni-app', '@dcloudio/uni-h5', '@dcloudio/uni-components']
  },
  server: {
    port: 5174,
    proxy: {
      '/api': {
        target: 'http://127.0.0.1:8090',
        changeOrigin: true
      }
    }
  }
})