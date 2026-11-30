export type ThemeMode = 'light' | 'dark'
export type ThemePreset = 'tide' | 'margin' | 'default' | 'cool' | 'galaxy' | 'deepseek' | 'newapi' | 'shadcn' | 'liquid'

export const DEFAULT_THEME_MODE: ThemeMode = 'dark'
export const DEFAULT_THEME_PRESET: ThemePreset = 'tide'

export const MODE_STORAGE_KEY = 'xinghai.theme'
export const PRESET_STORAGE_KEY = 'xinghai.preset'

/**
 * Labels live in the `theme` i18n namespace, keyed as `theme.<value>Label`.
 *
 * The swatches are the only hard-coded colours in the app: they preview a theme
 * that is not currently applied, so they cannot come from CSS variables. Keep
 * them in sync with `assets/css/themes/<value>.css`.
 */
export const THEME_PRESETS: { value: ThemePreset; swatch: string[] }[] = [
  { value: 'tide', swatch: ['#0c1721', '#74e3d4', '#ffd387'] },
  { value: 'shadcn', swatch: ['#ffffff', '#18181b', '#09090b'] },
  { value: 'margin', swatch: ['#f5f4ef', '#2e6b59', '#a9c7ce'] },
  { value: 'liquid', swatch: ['#eef1f8', '#0a74f0', '#c48cff'] },
  { value: 'newapi', swatch: ['#f7f8fa', '#3563e9', '#1c2434'] },
  { value: 'default', swatch: ['#faf9f5', '#c96442', '#141413'] },
  { value: 'cool', swatch: ['#08090f', '#7c7cff', '#2fd3a5'] },
  { value: 'galaxy', swatch: ['#0a0a18', '#a78bfa', '#4f82f6'] },
  { value: 'deepseek', swatch: ['#0a0a0a', '#6799fe', '#f9f8f8'] },
]

const themeOptions = {
  modeKey: MODE_STORAGE_KEY,
  presetKey: PRESET_STORAGE_KEY,
  defaultMode: DEFAULT_THEME_MODE,
  defaultPreset: DEFAULT_THEME_PRESET,
  presets: THEME_PRESETS.map(item => item.value),
}

function readStoredTheme(options: typeof themeOptions): { theme: ThemeMode; preset: ThemePreset } {
  try {
    const savedPreset = localStorage.getItem(options.presetKey) as ThemePreset | null
    const savedMode = localStorage.getItem(options.modeKey)
    const preset = savedPreset && options.presets.includes(savedPreset) ? savedPreset : options.defaultPreset
    const fallbackMode = preset === options.defaultPreset ? options.defaultMode : 'light'
    return { preset, theme: savedMode === 'light' || savedMode === 'dark' ? savedMode : fallbackMode }
  } catch {
    return { preset: options.defaultPreset, theme: options.defaultMode }
  }
}

export const NO_FLASH_THEME = `Object.assign(document.documentElement.dataset,(${readStoredTheme.toString()})(${JSON.stringify(themeOptions)}))`

const mode = ref<ThemeMode>(DEFAULT_THEME_MODE)
const preset = ref<ThemePreset>(DEFAULT_THEME_PRESET)

function apply() {
  if (!import.meta.client) return
  document.documentElement.dataset.theme = mode.value
  document.documentElement.dataset.preset = preset.value
}

export function useTheme() {
  function setMode(next: ThemeMode) {
    mode.value = next
    apply()
    if (import.meta.client) {
      try { localStorage.setItem(MODE_STORAGE_KEY, next) } catch { return }
    }
  }

  function toggleMode() {
    setMode(mode.value === 'dark' ? 'light' : 'dark')
  }

  function setPreset(next: ThemePreset) {
    preset.value = next
    apply()
    if (import.meta.client) {
      try {
        localStorage.setItem(MODE_STORAGE_KEY, mode.value)
        localStorage.setItem(PRESET_STORAGE_KEY, next)
      } catch { return }
    }
  }

  function initializeTheme() {
    if (!import.meta.client) return
    const restored = readStoredTheme(themeOptions)
    mode.value = restored.theme
    preset.value = restored.preset
    apply()
  }

  return {
    mode: readonly(mode),
    preset: readonly(preset),
    presets: THEME_PRESETS,
    setMode,
    toggleMode,
    setPreset,
    initializeTheme,
  }
}
