import { readFile, writeFile } from 'node:fs/promises'
import { createRequire } from 'node:module'
import { dirname } from 'node:path'
import { fileURLToPath } from 'node:url'

const web = createRequire(new URL('../../web/package.json', import.meta.url))
const nuxt = createRequire(web.resolve('nuxt/package.json'))
const viteBuilder = createRequire(nuxt.resolve('@nuxt/vite-builder'))
const { build } = createRequire(viteBuilder.resolve('vite'))('esbuild')
const { parse, compileScript } = web('vue/compiler-sfc')
const input = new URL('TidePreview.vue', import.meta.url)
const { descriptor, errors } = parse(await readFile(input, 'utf8'))
if (errors.length)
  throw new AggregateError(errors, 'Preview compilation failed')
const component = compileScript(descriptor, {
  id: 'tide',
  inlineTemplate: true,
  genDefaultAs: 'Preview',
  isProd: true,
})
const bundle = await build({
  stdin: {
    contents: `${component.content}\nimport { createApp } from 'vue'; createApp(Preview).mount('#app');`,
    resolveDir: dirname(web.resolve('./package.json')),
  },
  bundle: true,
  minify: true,
  write: false,
  define: {
    'process.env.NODE_ENV': '"production"',
    __VUE_OPTIONS_API__: 'true',
    __VUE_PROD_DEVTOOLS__: 'false',
    __VUE_PROD_HYDRATION_MISMATCH_DETAILS__: 'false',
  },
})
const output = new URL('tide-preview.html', import.meta.url)
const html = `<!doctype html><html lang="zh-CN"><head><meta charset="utf-8"><meta name="viewport" content="width=device-width,initial-scale=1"><meta name="color-scheme" content="dark"><title>星海 Router · 潮汐控制台 V2</title><style>${descriptor.styles[0].content}</style></head><body><div id="app"></div><script>${bundle.outputFiles[0].text.replace(/<\/script/gi, '<\\/script')}</script></body></html>`
await writeFile(output, html)
console.log(fileURLToPath(output))
