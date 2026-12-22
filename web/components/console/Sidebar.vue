<script setup lang="ts">
import { ArrowUpRight, Check, ChevronDown, ChevronsUpDown, Home, Layers, PanelLeftClose, PanelLeftOpen } from 'lucide-vue-next'
import { CollapsibleContent, CollapsibleRoot, CollapsibleTrigger } from 'reka-ui'
import { NAV_SECTIONS } from '~/src/nav'

const props = withDefaults(defineProps<{
  can?: (permission: string) => boolean
  siteName?: string
  iconUrl?: string
  collapsed?: boolean
  collapsible?: boolean
}>(), { can: () => false })

const emit = defineEmits<{ toggle: []; navigate: [] }>()
const route = useRoute()
const { t } = useI18n()
const { current: workspace, workspaces, ready: workspaceReady, loading: workspaceLoading, switchWorkspace } = useWorkspace()
const workspaceName = computed(() => workspace.value ? (workspace.value.is_personal ? t('console.workspacePersonal') : workspace.value.name) : t('console.workspaceLoading'))
const sections = computed(() => NAV_SECTIONS
  .map(section => ({ ...section, items: section.items.filter(item => !item.permission || props.can(item.permission)) }))
  .filter(section => section.items.length > 0))
const nav = ref<HTMLElement>()
const folded = ref(new Set<string>())
const area = ref('workspace')
const areas = computed(() => [
  { value: 'workspace', label: t('common.console') },
  { value: 'admin', label: t('nav.adminArea') },
])
const hasAdmin = computed(() => sections.value.some(section => section.items.some(item => item.permission)))
const visibleSections = computed(() => props.collapsed ? sections.value : sections.value
  .map(section => ({ ...section, items: section.items.filter(item => Boolean(item.permission) === (area.value === 'admin')) }))
  .filter(section => section.items.length))

function isActive(to: string) {
  return route.path === to || (to !== '/console' && route.path.startsWith(`${to}/`))
}

function toggleGroup(key: string, open: boolean) {
  if (open) folded.value.delete(key)
  else folded.value.add(key)
}

function revealCurrent() {
  const current = nav.value?.querySelector<HTMLElement>('[aria-current="page"]')
  if (!current || !nav.value) return
  const bounds = nav.value.getBoundingClientRect()
  const item = current.getBoundingClientRect()
  if (item.top < bounds.top || item.bottom > bounds.bottom) nav.value.scrollTop += item.top - bounds.top - (bounds.height - item.height) / 2
}

watch([() => route.path, sections, () => props.collapsed], () => {
  const section = sections.value.find(group => group.items.some(item => isActive(item.to)))
  area.value = section?.items.find(item => isActive(item.to))?.permission ? 'admin' : 'workspace'
  if (section) folded.value.delete(section.titleKey)
  void nextTick(revealCurrent)
}, { immediate: true })
watch(area, () => {
  if (nav.value) nav.value.scrollTop = 0
  void nextTick(revealCurrent)
})
onMounted(revealCurrent)
</script>

<template>
  <div class="flex h-full min-h-0 flex-col">
    <div :class="['flex h-14 shrink-0 items-center border-b border-line', collapsed ? 'justify-center px-2' : 'px-4']">
      <SiteLogo :name="siteName" :icon-url="iconUrl" :compact="collapsed" class="min-w-0 max-w-full" />
    </div>

    <div class="mx-3 mt-3 shrink-0">
      <UiDropdownMenu align="start" :side="collapsed ? 'right' : 'bottom'">
        <template #trigger>
          <button
            type="button"
            :class="['flex min-h-10 w-full items-center gap-2.5 rounded-control border border-line bg-paper py-2 text-left transition-colors duration-150 ease-out hover:bg-sunken focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-clay disabled:cursor-wait disabled:opacity-60', collapsed ? 'justify-center px-1' : 'px-3']"
            :aria-label="`${t('console.workspaceSwitch')} · ${workspaceName}`"
            :title="workspaceName"
            :disabled="!workspaceReady || workspaceLoading"
          >
            <Layers class="size-4 shrink-0 text-clay" aria-hidden="true" />
            <span v-if="!collapsed" class="min-w-0 flex-1 truncate text-[13px] font-medium text-ink">{{ workspaceName }}</span>
            <ChevronsUpDown v-if="!collapsed" class="size-3.5 shrink-0 text-muted" aria-hidden="true" />
          </button>
        </template>
        <UiDropdownItem as="label">{{ t('console.workspaceSwitch') }}</UiDropdownItem>
        <div class="max-h-64 overflow-y-auto">
          <UiDropdownItem v-for="item in workspaces" :key="item.id" :disabled="workspaceLoading" @select="switchWorkspace(item.id)">
            <Check class="size-4 shrink-0" :class="item.id === workspace?.id ? 'text-clay' : 'invisible'" aria-hidden="true" />
            <span class="max-w-52 truncate">{{ item.is_personal ? t('console.workspacePersonal') : item.name }}</span>
          </UiDropdownItem>
        </div>
        <UiDropdownItem as="separator" />
        <UiDropdownItem @select="navigateTo('/console/workspaces')">{{ t('console.workspaceManage') }}</UiDropdownItem>
      </UiDropdownMenu>
    </div>

    <UiTabs v-if="hasAdmin && !collapsed" v-model="area" stretch :items="areas" class="mx-3 mt-2 shrink-0" />
    <nav ref="nav" class="min-h-0 flex-1 space-y-3 overflow-y-auto overscroll-contain px-3 py-3" :aria-label="t('common.console')">
      <CollapsibleRoot v-for="section in visibleSections" :key="section.titleKey" :open="collapsed || !folded.has(section.titleKey)" @update:open="toggleGroup(section.titleKey, $event)">
        <CollapsibleTrigger v-if="!collapsed" class="group flex min-h-8 w-full items-center justify-between gap-2 rounded-control px-2.5 text-xs font-medium text-muted hover:bg-sunken hover:text-ink focus-visible:outline-2 focus-visible:outline-clay">
          {{ t(section.titleKey) }}
          <ChevronDown class="size-3.5 transition-transform duration-150 ease-out group-data-[state=closed]:-rotate-90 motion-reduce:transition-none" aria-hidden="true" />
        </CollapsibleTrigger>
        <div v-else class="mx-2 mb-2 border-t border-line" aria-hidden="true" />
        <CollapsibleContent class="space-y-0.5">
          <NuxtLink
            v-for="item in section.items"
            :key="item.to"
            :to="item.to"
            :class="[
              'console-nav-link flex min-h-11 items-center gap-2.5 rounded-control text-[13px] leading-5 transition-colors duration-150 ease-out focus-visible:outline-2 focus-visible:-outline-offset-2 focus-visible:outline-clay lg:min-h-9',
              collapsed ? 'justify-center px-2' : 'px-2.5 py-1.5',
              isActive(item.to) ? 'bg-clay-soft font-semibold text-clay' : 'text-ink hover:bg-sunken',
            ]"
            :aria-current="isActive(item.to) ? 'page' : undefined"
            :aria-label="collapsed ? t(item.labelKey) : undefined"
            :title="collapsed ? `${t(section.titleKey)} · ${t(item.labelKey)}` : t(item.labelKey)"
            @click="emit('navigate')"
          >
            <component :is="item.icon" :class="['size-[17px] shrink-0', !isActive(item.to) && 'text-muted']" :stroke-width="1.75" aria-hidden="true" />
            <span v-if="!collapsed" class="min-w-0 [overflow-wrap:anywhere]">{{ t(item.labelKey) }}</span>
          </NuxtLink>
        </CollapsibleContent>
      </CollapsibleRoot>
    </nav>

    <div :class="['mx-3 flex shrink-0 items-center gap-1 border-t border-line py-2', collapsed && 'flex-col']">
      <NuxtLink
        to="/"
        :class="['flex min-h-10 items-center gap-2.5 rounded-control text-[13px] text-muted transition-colors duration-150 ease-out hover:bg-sunken hover:text-ink focus-visible:outline-2 focus-visible:-outline-offset-2 focus-visible:outline-clay', collapsed ? 'size-10 justify-center' : 'min-w-0 flex-1 px-2.5']"
        :aria-label="t('common.home')"
        :title="collapsed ? t('common.home') : undefined"
      >
        <Home class="size-4 shrink-0" aria-hidden="true" />
        <template v-if="!collapsed">
          <span class="truncate">{{ t('common.home') }}</span>
          <ArrowUpRight class="size-3.5 shrink-0 text-muted" aria-hidden="true" />
        </template>
      </NuxtLink>
      <button
        v-if="collapsible"
        type="button"
        class="flex size-10 shrink-0 items-center justify-center rounded-control text-muted transition-colors duration-150 ease-out hover:bg-sunken hover:text-ink focus-visible:outline-2 focus-visible:-outline-offset-2 focus-visible:outline-clay"
        :aria-label="collapsed ? t('common.expandNav') : t('common.collapseNav')"
        :aria-expanded="!collapsed"
        :title="collapsed ? t('common.expandNav') : t('common.collapseNav')"
        @click="emit('toggle')"
      >
        <component :is="collapsed ? PanelLeftOpen : PanelLeftClose" class="size-[18px]" aria-hidden="true" />
      </button>
      <div v-else class="header-actions flex items-center sm:hidden">
        <SiteLocaleToggle />
        <SiteThemeToggle />
      </div>
    </div>
  </div>
</template>
