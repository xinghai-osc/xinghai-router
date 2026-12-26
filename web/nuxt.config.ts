import { readFileSync } from 'node:fs'
import { fileURLToPath } from 'node:url'
import tailwindcss from '@tailwindcss/vite'
import { legalVersion } from './lib/legal-version.mjs'
import en from './src/locales/en/site'
import zh from './src/locales/zh/site'
import zhHant from './src/locales/zh-Hant/site'

const legalVersions = Object.fromEntries(['terms', 'privacy'].map(name => [
  `${name}_version`,
  legalVersion(readFileSync(new URL(`./pages/${name}.vue`, import.meta.url), 'utf8'), { en, zh, 'zh-Hant': zhHant }),
]))

const publicRoutes = ['/', '/auth', '/auth/reset', '/redeem', '/activity', '/models', '/performance', '/rankings', '/pricing', '/terms', '/privacy']
const seoRoutes = [...publicRoutes, '/robots.txt', '/sitemap.xml']
const noindexHeaders = { headers: { 'X-Robots-Tag': 'noindex, nofollow' } }

export default defineNuxtConfig({
  modules: ['@nuxt/eslint'],
  runtimeConfig: {
    public: {
      siteUrl: '',
      legalVersions,
    },
  },
  css: ['~/assets/css/main.css'],
  components: [{ path: '~/components', pathPrefix: true }],
  experimental: { payloadExtraction: false },
  app: {
    buildAssetsDir: '/_nuxt/v2/',
    pageTransition: { name: 'page', mode: 'out-in' },
    head: {
      link: [],
    },
  },
  hooks: {
    'build:manifest'(manifest) {
      for (const chunk of Object.values(manifest)) {
        if (chunk.src?.includes('/@lobehub/icons-static-svg/icons/')) {
          const icon = manifest[chunk.file]
          if (icon) icon.prefetch = false
        }
        if (chunk.dynamicImports) {
          chunk.dynamicImports = chunk.dynamicImports.filter(id =>
            !id.startsWith('src/locales/') && id !== 'components/site/CodeSample.vue' && id !== 'components/site/PlanCards.vue')
        }
      }
    },
    // /design is an internal style guide with hard-coded copy — it is the one
    // page exempt from the i18n rule, so it must never reach production.
    'pages:extend'(pages) {
      if (process.env.NODE_ENV !== 'production') return
      const index = pages.findIndex(page => page.path === '/design')
      if (index >= 0) pages.splice(index, 1)
    },
  },
  // Disable sourcemaps in production — kills server-side .map generation
  // (117 files, ~3 MB) and reduces build time & memory. Nuxt default resolves
  // to { server: true, client: dev }, so only server maps are lost in prod.
  sourcemap: false,
  vite: {
    plugins: [tailwindcss()],
    build: {
      // Skip gzip-size reporting saves a small amount of build time per chunk
      reportCompressedSize: false,
      chunkSizeWarningLimit: 1024,
    },
  },
  nitro: {
    serveStatic: true,
    publicAssets: [{ baseURL: '/_nuxt/v2/site/', dir: fileURLToPath(new URL('./public/', import.meta.url)) }],
    prerender: {
      routes: seoRoutes,
      crawlLinks: false,
      // Default concurrency is 1 (sequential) — these independent routes benefit
      // from parallel rendering during static generation.
      concurrency: 8,
    },
  },
  routeRules: {
    ...Object.fromEntries(seoRoutes.map(route => [route, { prerender: true }])),
    '/auth': { prerender: true, ...noindexHeaders },
    '/auth/**': { prerender: true, ...noindexHeaders },
    '/redeem': { prerender: true, ...noindexHeaders },
    '/activity': { prerender: true, ...noindexHeaders },
    '/console': noindexHeaders,
    '/console/**': noindexHeaders,
    '/card.png': { headers: { 'Cache-Control': 'public, max-age=86400, stale-while-revalidate=604800' } },
    '/card.webp': { headers: { 'Cache-Control': 'public, max-age=86400, stale-while-revalidate=604800' } },
    '/og-image.png': { headers: { 'Cache-Control': 'public, max-age=86400, stale-while-revalidate=604800' } },
    '/favicon.svg': { headers: { 'Cache-Control': 'public, max-age=86400, stale-while-revalidate=604800' } },
  },
  devServer: { port: 5173, host: '127.0.0.1' },
  compatibilityDate: '2026-07-16',
})
