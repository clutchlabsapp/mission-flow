<script setup lang="ts">
import { TYPING_PAUSE } from '../typing'
import { computed, nextTick, onBeforeUnmount, ref, watch } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { api } from '../api'
import HelpEditor from '../components/HelpEditor.vue'
import { session } from '../session'
import type { HelpEntry, HelpFound, HelpPage } from '../types'
import T from '../components/T.vue'
import { t } from '../i18n'

// The help pages: a tree of them beside the one being read, and a search
// across them all. Administrators write them here too.
const route = useRoute()
const router = useRouter()
const isAdmin = computed(() => !!session.user?.isAdmin)

const pages = ref<HelpEntry[]>([])
const page = ref<HelpPage | null>(null)
const missing = ref(false)
const error = ref('')
/** 'edit' this page, or write a 'new' one under parentForNew. */
const editing = ref<'edit' | 'new' | null>(null)
const parentForNew = ref<string | null>(null)

const slug = computed(() => (route.params.slug as string | undefined) || 'index')

async function loadList() {
  pages.value = (await api.get<{ pages: HelpEntry[] }>('/help')).pages
}

async function loadPage() {
  error.value = ''
  missing.value = false
  editing.value = null
  try {
    page.value = await api.get<HelpPage>(`/help/pages/${slug.value}`)
  } catch (e) {
    page.value = null
    if ((e as { status?: number }).status === 404) {
      // The front page may have been removed: open the first there is.
      if (slug.value === 'index' && pages.value.length) return router.replace(`/help/${pages.value[0].slug}`)
      missing.value = true
    } else {
      error.value = (e as Error).message
    }
    return
  }
  await nextTick()
  if (route.hash) document.getElementById(decodeURIComponent(route.hash.slice(1)))?.scrollIntoView()
  else window.scrollTo(0, 0)
}

watch(slug, async () => {
  if (!pages.value.length) await loadList().catch((e) => { error.value = (e as Error).message })
  await loadPage()
}, { immediate: true })
watch(() => route.hash, (hash) => {
  if (hash) document.getElementById(decodeURIComponent(hash.slice(1)))?.scrollIntoView()
})

// The tree shows the top pages, and opens the branch the reader is in.
const byId = computed(() => new Map(pages.value.map((p) => [p.id, p])))
const depthOf = (p: HelpEntry) => {
  let n = 0
  for (let at = p.parentId; at && n < 20; at = byId.value.get(at)?.parentId ?? null) n++
  return n
}
const openIds = computed(() => {
  const open = new Set<string>()
  for (let at: string | null = page.value?.id ?? null; at && !open.has(at); at = byId.value.get(at)?.parentId ?? null) open.add(at)
  return open
})
const tree = computed(() => pages.value
  .filter((p) => {
    for (let at = p.parentId; at; at = byId.value.get(at)?.parentId ?? null) {
      if (!openIds.value.has(at)) return false
    }
    return true
  })
  .map((p) => ({ ...p, depth: depthOf(p), hasChildren: pages.value.some((q) => q.parentId === p.id) })))

// Where the page sits: its parents, nearest last.
const trail = computed(() => {
  const out: HelpEntry[] = []
  for (let at = page.value?.parentId ?? null; at && out.length < 20; at = byId.value.get(at)?.parentId ?? null) {
    const p = byId.value.get(at)
    if (p) out.unshift(p)
  }
  return out
})

// Searching replaces the tree with what matched.
const query = ref('')
const results = ref<HelpFound[] | null>(null)
let timer: ReturnType<typeof setTimeout> | undefined
watch(query, (q) => {
  clearTimeout(timer)
  if (!q.trim()) {
    results.value = null
    return
  }
  timer = setTimeout(async () => {
    try {
      results.value = (await api.get<{ results: HelpFound[] }>(`/help/search?q=${encodeURIComponent(q)}`)).results
    } catch (e) {
      error.value = (e as Error).message
    }
  }, TYPING_PAUSE)
})
onBeforeUnmount(() => clearTimeout(timer))

/** Links between pages stay in the app rather than reloading it. */
function follow(event: MouseEvent) {
  const link = (event.target as HTMLElement).closest('a')
  const href = link?.getAttribute('href')
  if (!link || !href || link.target || event.ctrlKey || event.metaKey || event.shiftKey) return
  if (href.startsWith('/help/') || href === '/help') {
    event.preventDefault()
    router.push(href)
  }
}

// Administrators' changes.
function startNew(parentId: string | null) {
  parentForNew.value = parentId
  editing.value = 'new'
}

async function saved(next: HelpPage) {
  editing.value = null
  await loadList()
  if (next.slug !== slug.value) await router.push(`/help/${next.slug}`)
  else page.value = next
}

const siblings = computed(() => pages.value.filter((p) => page.value && p.parentId === page.value.parentId))
const place = computed(() => siblings.value.findIndex((p) => p.id === page.value?.id))

async function act(work: () => Promise<unknown>) {
  error.value = ''
  try {
    await work()
  } catch (e) {
    error.value = (e as Error).message
  }
}

const move = (delta: number) => act(async () => {
  page.value = await api.post<HelpPage>(`/admin/help/${page.value!.id}/move`,
    { parentId: page.value!.parentId, position: place.value + delta })
  await loadList()
})

const reset = () => act(async () => {
  const warning = page.value!.edited ? ` ${t('help.theChangesMadeTo')}` : ''
  if (!confirm(t('help.putBackToThe', { title: page.value!.title, warning }))) return
  page.value = await api.post<HelpPage>(`/admin/help/${page.value!.id}/reset`)
  await loadList()
})

const remove = () => act(async () => {
  const p = page.value!
  const back = p.shipped ? ` ${t('help.resettingCannotBringIt')}` : ''
  if (!confirm(t('help.deleteTheHelpPage', { title: p.title, back }))) return
  await api.del(`/admin/help/${p.id}`)
  const parent = p.parentId ? byId.value.get(p.parentId) : undefined
  await loadList()
  await router.push(parent ? `/help/${parent.slug}` : '/help')
})
</script>

<template>
  <div class="page-header">
    <div>
      <h1>{{ t('nav.page.help') }}</h1>
      <div class="sub">{{ t('help.howMissionflowWorksAnd') }}</div>
    </div>
    <button v-if="isAdmin && !editing" class="btn btn-outline-secondary" @click="startNew(null)">{{ t('help.newTopLevelPage') }}</button>
  </div>

  <div v-if="error" class="alert alert-danger">{{ error }}</div>

  <div class="help-layout">
    <aside class="help-nav">
      <input v-model="query" class="form-control" type="search" :placeholder="t('help.searchHelp')" :aria-label="t('help.searchHelp')" />
      <div v-if="results" class="results">
        <div v-if="!results.length" class="muted">{{ t('help.nothingMatches') }}</div>
        <router-link v-for="r in results" :key="r.slug" :to="`/help/${r.slug}`" class="result" @click="query = ''">
          <strong>{{ r.title }}</strong>
          <span class="muted">{{ r.snippet }}</span>
        </router-link>
      </div>
      <nav v-else :aria-label="t('help.helpPages')">
        <router-link
          v-for="p in tree" :key="p.id" :to="`/help/${p.slug}`" class="tree-item"
          :class="{ current: p.id === page?.id, branch: p.hasChildren }" :style="{ paddingLeft: `${8 + p.depth * 14}px` }"
        >
          {{ p.title }}
          <span v-if="isAdmin && p.adminOnly" class="badge rounded-pill bg-body-secondary text-body-secondary" :title="t('help.onlyAdministratorsSeeThis')">{{ t('help.admins') }}</span>
        </router-link>
      </nav>
    </aside>

    <div class="help-main">
      <HelpEditor
        v-if="editing" :key="editing + (page?.id ?? '')" :page="editing === 'edit' ? page : null" :parent-id="parentForNew"
        :pages="pages" @saved="saved" @cancel="editing = null"
      />
      <template v-else-if="page">
        <div v-if="trail.length" class="trail">
          <template v-for="p in trail" :key="p.id">
            <router-link :to="`/help/${p.slug}`">{{ p.title }}</router-link> ›
          </template>
        </div>
        <div class="title-row">
          <h2>{{ page.title }}</h2>
          <div v-if="isAdmin" class="btn-row">
            <button class="btn btn-outline-secondary" @click="editing = 'edit'">{{ t('common.edit') }}</button>
            <button class="btn btn-outline-secondary" @click="startNew(page.id)">{{ t('help.newPageUnderThis') }}</button>
            <button class="btn btn-outline-secondary" :disabled="place <= 0" :aria-label="t('common.moveUp')" :title="t('common.moveUp')" @click="move(-1)">↑</button>
            <button class="btn btn-outline-secondary" :disabled="place < 0 || place >= siblings.length - 1" :aria-label="t('common.moveDown')" :title="t('common.moveDown')" @click="move(1)">↓</button>
            <button v-if="page.shipped && (page.edited || page.updateAvailable)" class="btn btn-outline-secondary" @click="reset">{{ t('help.resetToOriginal') }}</button>
            <button class="btn btn-outline-danger" @click="remove">{{ t('common.delete') }}</button>
          </div>
        </div>
        <div v-if="isAdmin && page.updateAvailable" class="alert alert-info">
          <T k="help.aNewerVersionOf"><template #bold><strong>{{ t('help.resetToOriginal') }}</strong></template></T>
        </div>
        <div v-if="isAdmin && page.adminOnly" class="muted note">{{ t('help.onlyAdministratorsSeeThisPage') }}</div>
        <!-- eslint-disable-next-line vue/no-v-html -- made safe by the server -->
        <article class="help-content" @click="follow" v-html="page.html"></article>
      </template>
      <div v-else-if="missing" class="empty">
        <T k="help.thereIsNoHelp"><template #link><router-link to="/help">{{ t('help.goToTheFirst') }}</router-link></template></T>
      </div>
    </div>
  </div>
</template>

<style scoped>
.help-layout { display: grid; grid-template-columns: 260px minmax(0, 1fr); gap: 24px; align-items: start; }
.help-nav { position: sticky; top: 12px; max-height: calc(100vh - 24px); overflow: auto; display: flex; flex-direction: column; gap: 10px; }
.help-nav nav { display: flex; flex-direction: column; }
.tree-item {
  display: flex; gap: 6px; align-items: center; justify-content: space-between;
  padding: 5px 8px; border-radius: 6px; color: var(--text); text-decoration: none; font-size: 14px;
}
.tree-item:hover { background: var(--surface-2); }
.tree-item.branch { font-weight: 600; }
.tree-item.current { background: var(--surface-3); }
.results { display: flex; flex-direction: column; gap: 4px; }
.result { display: flex; flex-direction: column; padding: 6px 8px; border-radius: 6px; color: var(--text); text-decoration: none; font-size: 13px; }
.result:hover { background: var(--surface-2); }
.help-main { min-width: 0; }
.trail { font-size: 13px; color: var(--muted); margin-bottom: 4px; }
.title-row { display: flex; gap: 12px; align-items: center; justify-content: space-between; flex-wrap: wrap; margin-bottom: 12px; }
.title-row h2 { margin: 0; font-size: 26px; }
.note { margin-bottom: 8px; font-size: 13px; }
@media (max-width: 860px) {
  .help-layout { grid-template-columns: minmax(0, 1fr); }
  .help-nav { position: static; max-height: 280px; }
}
</style>
