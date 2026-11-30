import assert from 'node:assert/strict'
import { readFile } from 'node:fs/promises'
import { test } from 'node:test'
import { setImmediate } from 'node:timers/promises'
import vm from 'node:vm'
import ts from 'typescript'
import { computed, effectScope, isProxy, nextTick, onScopeDispose, reactive, ref, shallowRef, watch } from 'vue'

const api = await readFile(new URL('../src/api.ts', import.meta.url), 'utf8')
const resource = await readFile(new URL('../composables/useResource.ts', import.meta.url), 'utf8')
const page = await readFile(new URL('../pages/console/logs.vue', import.meta.url), 'utf8')

function run(source, context) {
  const { outputText } = ts.transpileModule(source.replaceAll('import.meta.client', 'true'), {
    compilerOptions: { module: ts.ModuleKind.CommonJS, target: ts.ScriptTarget.ES2022 },
  })
  vm.runInContext(`(function () { ${outputText}\n})()`, context)
}

function logPage(canRead = true) {
  const permission = ref(canRead)
  const calls = []
  const mounted = []
  const scope = effectScope()
  const http = vm.createContext({
    exports: {}, Headers, AbortController, URLSearchParams,
    fetch(url, { signal }) {
      const { pathname, search } = new URL(url, 'https://router.test')
      const type = { '/api/admin/usage-logs': 'list', '/api/admin/usage-stats': 'stats', '/api/admin/request-logs': 'requests' }[pathname]
      assert.ok(type)
      return new Promise((resolve, reject) => calls.push({ type, query: search, signal, resolve: data => resolve(Response.json(data)), reject }))
    },
  })
  run(api, http)
  const { endpoints } = http.exports
  const context = vm.createContext({
    exports: {}, AbortController, URLSearchParams, computed, onScopeDispose, reactive, ref, shallowRef, watch,
    definePageMeta() {}, onMounted: fn => mounted.push(fn),
    useI18n: () => ({ t: (key, params) => params?.value ?? key }),
    useAccount: () => ({ can: perm => perm === 'logs.read' && permission.value }),
    require: () => ({ endpoints, ApiError: Error, formatNumber: String, formatMoney: String, formatCompact: String }),
  })
  run(resource, context)
  Object.assign(context, context.exports)
  const script = page.split('<script setup lang="ts">')[1].split('</script>')[0]
  scope.run(() => {
    run(`${script}\nObject.assign(exports, { applyFilters, goToPage, filters, pageSize, tab, usage, statTiles, range, hasNextPage, exactTotal, pageLabel })`, context)
    for (const mount of mounted) mount()
  })
  return { ...context.exports, calls, permission, scope }
}

const result = (id = 'a') => ({ data: [{ request_id: id }], total: 500, page_size: 50, page: 1 })

test('log search shares identical work, aborts superseded work and cannot commit a late result', async () => {
  const f = logPage()
  assert.deepEqual(f.calls.map(c => c.type), ['list', 'stats'])
  const first = f.applyFilters()
  assert.equal(f.calls.length, 2)
  f.filters.model = ' gpt_% '
  f.filters.request_id = ' r%_ '
  f.filters.status = 'error'
  f.filters.user_id = '12'
  f.filters.group_id = 'group-a'
  f.filters.channel_id = '34'
  const next = f.applyFilters()
  assert.equal(f.calls.length, 4)
  assert.ok(f.calls.slice(0, 2).every(c => c.signal.aborted))
  const [list, stats] = f.calls.slice(2)
  const params = new URLSearchParams(stats.query)
  assert.deepEqual(Object.fromEntries(params), {
    user_id: '12', model: 'gpt_%', channel_id: '34', group_id: 'group-a', status: 'error', request_id: 'r%_',
    start: f.range.start.toISOString(), end: f.range.end.toISOString(),
  })
  params.set('page', '1')
  params.set('page_size', '50')
  assert.equal(list.query, `?include_total=0&${params}`)
  list.resolve(result('latest'))
  stats.resolve({ total_requests: 17, avg_first_token_ms: 0 })
  await next
  assert.equal(f.statTiles.value.at(-1).value, 0)
  f.calls[0].resolve(result('late'))
  f.calls[1].resolve({ total_requests: 9999 })
  await first
  assert.equal(f.usage.data.value.data[0].request_id, 'latest')
  assert.equal(isProxy(f.usage.data.value.data[0]), false)
  assert.equal(f.usage.pending.value, false)
  assert.equal(f.exactTotal.value, 17)
  f.scope.stop()
})

test('page size and paging reuse matching stats, while search and permission changes refresh them', async () => {
  const f = logPage(false)
  assert.equal(f.calls.length, 0)
  f.permission.value = true
  await nextTick()
  f.calls[0].resolve(result())
  f.calls[1].resolve({ total_requests: 500, avg_first_token_ms: null })
  await setImmediate()
  assert.equal(f.statTiles.value.at(-1).value, 'common.none')
  f.filters.model = 'unsubmitted'
  f.pageSize.value = '200'
  await nextTick()
  assert.deepEqual(f.calls.map(c => c.type), ['list', 'stats', 'list'])
  assert.equal(new URLSearchParams(f.calls[2].query).has('model'), false)
  assert.equal(new URLSearchParams(f.calls[2].query).get('page_size'), '200')
  f.calls[2].resolve(result())
  await setImmediate()
  const pageTwo = f.goToPage(2)
  assert.equal(f.calls.length, 4)
  assert.equal(new URLSearchParams(f.calls[3].query).get('page'), '2')
  f.calls[3].resolve(result())
  await pageTwo
  f.applyFilters()
  assert.deepEqual(f.calls.slice(4).map(c => c.type), ['list', 'stats'])
  f.permission.value = false
  await nextTick()
  assert.ok(f.calls.slice(4).every(c => c.signal.aborted))
  assert.equal(f.usage.data.value.data.length, 0)
  f.tab.value = 'requests'
  await nextTick()
  assert.equal(f.calls.length, 6)
  f.permission.value = true
  await nextTick()
  assert.equal(f.calls[6].type, 'requests')
  f.scope.stop()
  assert.ok(f.calls[6].signal.aborted)
})

const lightPage = (page, more) => ({ data: [{ request_id: `row-${page}` }], page, page_size: 50, has_more: more })

test('light pages navigate while stats are pending, after an error and when a completed total lags the list', async () => {
  const f = logPage()
  f.calls[0].resolve(lightPage(1, true))
  await setImmediate()
  assert.equal(f.exactTotal.value, null)
  assert.equal(f.pageLabel.value, 'common.page')
  assert.equal(f.hasNextPage.value, true)
  const second = f.goToPage(2)
  f.calls[2].resolve(lightPage(2, true))
  await second
  f.calls[1].reject(new Error('stats unavailable'))
  await setImmediate()
  assert.equal(f.exactTotal.value, null)
  assert.equal(f.pageLabel.value, 'common.page')
  const third = f.goToPage(3)
  assert.deepEqual(f.calls.map(call => call.type), ['list', 'stats', 'list', 'list'])
  f.calls[3].resolve({ ...lightPage(3, false), data: [] })
  await third
  assert.equal(f.goToPage(4), undefined)
  const back = f.goToPage(2)
  f.calls[4].resolve(lightPage(2, false))
  await back

  f.filters.model = 'current'
  const refresh = f.applyFilters()
  f.calls[5].resolve(lightPage(1, true))
  f.calls[6].resolve({ total_requests: 1 })
  await refresh
  assert.equal(f.exactTotal.value, 1)
  assert.equal(f.pageLabel.value, 'common.page')
  const newer = f.goToPage(2)
  f.calls[7].resolve(lightPage(2, false))
  await newer
  assert.equal(f.hasNextPage.value, false)
  assert.equal(f.goToPage(3), undefined)
  f.scope.stop()
})

test('new filters hide previous statistics and discard old lists, including the zero-result case', async () => {
  const f = logPage()
  f.calls[0].resolve(lightPage(1, true))
  f.calls[1].resolve({ total_requests: 123 })
  await setImmediate()
  assert.equal(f.exactTotal.value, 123)
  assert.equal(f.pageLabel.value, 'admin.pageOf')
  const old = f.goToPage(2)
  f.filters.model = 'empty'
  const fresh = f.applyFilters()
  f.calls[3].resolve({ ...lightPage(1, false), data: [] })
  await setImmediate()
  assert.equal(f.exactTotal.value, null)
  f.calls[2].resolve(lightPage(2, true))
  await old
  assert.equal(f.hasNextPage.value, false)
  f.calls[4].resolve({ total_requests: 0 })
  await fresh
  assert.equal(f.exactTotal.value, 0)
  assert.equal(f.pageLabel.value, 'admin.pageOf')
  f.scope.stop()
})
