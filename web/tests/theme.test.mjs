import assert from 'node:assert/strict'
import { readFile } from 'node:fs/promises'
import { test } from 'node:test'
import vm from 'node:vm'
import ts from 'typescript'
import { readonly, ref } from 'vue'

const root = new URL('../', import.meta.url)
const source = await readFile(new URL('composables/useTheme.ts', root), 'utf8')
const compiled = ts.transpileModule(source.replaceAll('import.meta.client', 'true'), {
  compilerOptions: { module: ts.ModuleKind.CommonJS, target: ts.ScriptTarget.ES2022 },
}).outputText
const legacyPresets = ['margin', 'liquid', 'newapi', 'shadcn', 'default', 'cool', 'galaxy', 'deepseek']

function fixture(saved = {}, blocked = false) {
  const storage = new Map(Object.entries(saved))
  const context = vm.createContext({
    exports: {}, ref, readonly,
    document: { documentElement: { dataset: {} } },
    localStorage: {
      getItem(key) {
        if (blocked) throw new Error('Storage unavailable')
        return storage.get(key) ?? null
      },
      setItem(key, value) {
        if (blocked) throw new Error('Storage unavailable')
        storage.set(key, value)
      },
    },
  })
  vm.runInContext(compiled, context)
  return { context, storage, theme: context.exports.useTheme() }
}

function checkRestoration(saved, preset, mode, blocked = false) {
  const { context, theme, storage } = fixture(saved, blocked)
  vm.runInContext(context.exports.NO_FLASH_THEME, context)
  const dataset = context.document.documentElement.dataset
  assert.deepEqual(dataset, { preset, theme: mode })
  theme.initializeTheme()
  assert.equal(theme.mode.value, mode)
  assert.equal(theme.preset.value, preset)
  assert.deepEqual(dataset, { preset, theme: mode })
  assert.deepEqual(Object.fromEntries(storage), saved)
  return { theme, dataset, storage }
}

test('new visitors get Tide dark from the server head through hydration', async () => {
  const app = await readFile(new URL('app.vue', root), 'utf8')
  assert.match(app, /useServerHead\(\{\s*htmlAttrs: \{ 'data-theme': DEFAULT_THEME_MODE, 'data-preset': DEFAULT_THEME_PRESET \}/)
  assert.match(app, /innerHTML: NO_FLASH_THEME, tagPosition: 'head', tagPriority: 'critical'/)
  checkRestoration({}, 'tide', 'dark')
})

test('both axes restore independently for all historical presets and Tide', () => {
  for (const preset of ['tide', ...legacyPresets]) {
    checkRestoration({ 'xinghai.preset': preset }, preset, preset === 'tide' ? 'dark' : 'light')
    for (const mode of ['light', 'dark']) {
      checkRestoration({ 'xinghai.theme': mode, 'xinghai.preset': preset }, preset, mode)
    }
  }
  checkRestoration({ 'xinghai.theme': 'light' }, 'tide', 'light')
  checkRestoration({ 'xinghai.theme': 'dark' }, 'tide', 'dark')
})

test('unknown settings and unavailable storage keep first paint and controls consistent', () => {
  checkRestoration({ 'xinghai.theme': 'invalid', 'xinghai.preset': 'unknown' }, 'tide', 'dark')
  checkRestoration({ 'xinghai.theme': 'light', 'xinghai.preset': 'unknown' }, 'tide', 'light')
  checkRestoration({ 'xinghai.theme': 'invalid', 'xinghai.preset': 'galaxy' }, 'galaxy', 'light')
  const { theme, dataset } = checkRestoration({ 'xinghai.preset': 'galaxy' }, 'tide', 'dark', true)
  theme.toggleMode()
  theme.setPreset('shadcn')
  assert.deepEqual(dataset, { preset: 'shadcn', theme: 'light' })
})

test('changing a preset preserves the current mode through reloads in either direction', () => {
  for (const [initial, from, to, mode] of [[{}, 'tide', 'shadcn', 'dark'], [{ 'xinghai.preset': 'margin' }, 'margin', 'tide', 'light']]) {
    const { theme, storage } = checkRestoration(initial, from, mode)
    theme.setPreset(to)
    checkRestoration(Object.fromEntries(storage), to, mode)
    theme.toggleMode()
    checkRestoration(Object.fromEntries(storage), to, mode === 'dark' ? 'light' : 'dark')
  }
})

function luminance(hex) {
  const channels = hex.match(/../g).map(value => Number.parseInt(value, 16) / 255)
  const [r, g, b] = channels.map(value => value <= 0.04045 ? value / 12.92 : ((value + 0.055) / 1.055) ** 2.4)
  return 0.2126 * r + 0.7152 * g + 0.0722 * b
}

test('Tide and shadcn keep their body, button and status text readable in both modes', async () => {
  const pairs = [['ink', 'paper'], ['muted', 'surface'], ['faint', 'sunken'], ['clay', 'clay-ink'], ['warn', 'warn-soft'], ['success', 'success-soft'], ['danger', 'danger-soft']]
  for (const preset of ['tide', 'shadcn']) {
    const css = await readFile(new URL(`assets/css/themes/${preset}.css`, root), 'utf8')
    for (const mode of ['light', 'dark']) {
      const selector = `:root[data-preset='${preset}']${mode === 'dark' ? "[data-theme='dark']" : ''} {`
      const block = css.split(selector)[1].split('}')[0]
      const colors = Object.fromEntries(Array.from(block.matchAll(/--([\w-]+): #([\da-f]{6});/g), ([, token, hex]) => [token, luminance(hex)]))
      for (const [foreground, background] of pairs) {
        const [lighter, darker] = [colors[foreground], colors[background]].sort((a, b) => b - a)
        const contrast = (lighter + 0.05) / (darker + 0.05)
        assert.ok(contrast >= 4.5, `${preset} ${mode}: ${foreground} on ${background} (${contrast.toFixed(2)}:1)`)
      }
    }
  }
})

test('the menu leads with Tide and shadcn and all presets provide styles and three translations', async () => {
  const { theme } = fixture()
  const values = Array.from(theme.presets, item => item.value)
  assert.deepEqual(values.slice(0, 2), ['tide', 'shadcn'])
  assert.deepEqual(values.toSorted(), ['tide', ...legacyPresets].sort())
  const cssImports = await readFile(new URL('assets/css/main.css', root), 'utf8')
  const translations = await Promise.all(['zh', 'zh-Hant', 'en'].map(locale => readFile(new URL(`src/locales/${locale}/theme.ts`, root), 'utf8')))
  for (const value of values) {
    assert.ok(cssImports.includes(`./themes/${value}.css`))
    const css = await readFile(new URL(`assets/css/themes/${value}.css`, root), 'utf8')
    assert.ok(css.includes(`[data-preset='${value}'] {`))
    assert.ok(css.includes(`[data-preset='${value}'][data-theme='dark']`))
    for (const messages of translations) {
      assert.ok(messages.includes(`${value}Label:`))
      assert.ok(messages.includes(`${value}Hint:`))
      assert.match(messages, /choosePreset: '.*\{name\}.*'/)
    }
  }
})
