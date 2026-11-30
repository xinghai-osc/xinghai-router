import { ApiError } from '../src/api'

function errorMessage(cause: unknown, fallback: string, requestIdLabel: (id: string) => string): string {
  if (!(cause instanceof Error)) return fallback
  return cause instanceof ApiError && cause.requestId ? `${cause.message} (${requestIdLabel(cause.requestId)})` : cause.message
}

/**
 * Minimal client-side resource loader for console views.
 *
 * Console pages are behind auth and must not be prerendered, so they fetch on
 * mount rather than through Nuxt's useAsyncData.
 */
export function useResource<T>(loader: () => Promise<T>, initial: T, options: { immediate?: boolean } = {}) {
  const { t } = useI18n()
  const data = ref<T>(initial) as Ref<T>
  const pending = ref(false)
  const error = ref('')
  let loaded = false
  let requestId = 0
  let activeRequest: Promise<void> | null = null
  let queuedRequest: Promise<void> | null = null

  function startRequest() {
    const currentRequestId = ++requestId
    const request = (async () => {
      pending.value = true
      error.value = ''
      try {
        const next = await loader()
        if (currentRequestId === requestId) {
          data.value = next
          loaded = true
        }
      } catch (cause) {
        if (currentRequestId === requestId) {
          loaded = false
          error.value = errorMessage(cause, t('common.loadFailed'), id => t('common.requestId', { id }))
        }
      } finally {
        if (currentRequestId === requestId) pending.value = false
      }
    })()
    const trackedRequest = request.finally(() => {
      if (activeRequest === trackedRequest) activeRequest = null
    })
    activeRequest = trackedRequest
    return trackedRequest
  }

  function refresh() {
    if (!activeRequest) return startRequest()

    requestId += 1
    if (!queuedRequest) {
      const currentRequest = activeRequest
      queuedRequest = currentRequest.then(() => {
        queuedRequest = null
        return startRequest()
      })
    }
    return queuedRequest
  }

  function load() {
    if (queuedRequest) return queuedRequest
    if (activeRequest) return activeRequest
    return loaded ? Promise.resolve() : startRequest()
  }

  if (import.meta.client && options.immediate !== false) onMounted(refresh)

  return { data, pending, error, load, refresh }
}

export function useQueryResource<T>(loader: (query: string, signal: AbortSignal) => Promise<T>, initial: T) {
  const { t } = useI18n()
  const data = shallowRef<T>(initial)
  const pending = ref(false)
  const error = ref('')
  let loadedQuery: string | undefined
  let active: { query: string; controller: AbortController; promise: Promise<void> } | undefined

  function load(query: string, refresh = false) {
    if (active?.query === query) return active.promise
    if (!active && !refresh && query === loadedQuery) return Promise.resolve()
    active?.controller.abort()
    const controller = new AbortController()
    pending.value = true
    error.value = ''
    loadedQuery = undefined
    const promise = loader(query, controller.signal).then((result) => {
      if (controller.signal.aborted) return
      data.value = result
      loadedQuery = query
    }).catch((cause: unknown) => {
      if (!controller.signal.aborted) error.value = errorMessage(cause, t('common.loadFailed'), id => t('common.requestId', { id }))
    }).finally(() => {
      if (controller.signal.aborted) return
      active = undefined
      pending.value = false
    })
    active = { query, controller, promise }
    return promise
  }

  function reset() {
    active?.controller.abort()
    active = undefined
    loadedQuery = undefined
    data.value = initial
    pending.value = false
    error.value = ''
  }

  onScopeDispose(reset)
  return { data, pending, error, load, reset }
}

/**
 * Wraps a mutating action with busy state and toast-friendly error capture.
 * Returns true when the action completed without throwing.
 */
export function useAction() {
  const { t } = useI18n()
  const busy = ref(false)
  const error = ref('')

  async function run(work: () => Promise<unknown>): Promise<boolean> {
    if (busy.value) return false
    busy.value = true
    error.value = ''
    try {
      await work()
      return true
    } catch (cause) {
      error.value = errorMessage(cause, t('common.actionFailed'), id => t('common.requestId', { id }))
      return false
    } finally {
      busy.value = false
    }
  }

  return { busy, error, run }
}
