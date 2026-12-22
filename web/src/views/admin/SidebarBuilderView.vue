<script setup lang="ts">
// Builds a sidebar: its groups, their order, the links in each, and the
// profiles that share it. Anything left out is hidden from those people.
// Only what at least one of its profiles can open is offered, so an object
// none of them can read never is.
import { computed, onMounted, ref, watch } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { api } from '../../api'
import HelpTip from '../../components/HelpTip.vue'
import { moved, navLabel, navTypeLabels, sameItem, type NavGroup, type NavItem, type NavItemType, type SidebarDef, type SidebarOption } from '../../nav'
import { refreshNav } from '../../session'
import { useUnsavedGuard } from '../../unsaved'
import { t } from '../../i18n'

const route = useRoute()
const router = useRouter()
const id = computed(() => (route.params.id as string | undefined) ?? '')

const name = ref('')
const groups = ref<NavGroup[]>([])
const isDefault = ref(false)
const chosenProfiles = ref<string[]>([])
const others = ref<SidebarDef[]>([])
const profiles = ref<{ id: string; name: string }[]>([])
const allOptions = ref<SidebarOption[]>([])
const standard = ref<NavGroup[]>([])
const error = ref('')
const saved = ref('')
const busy = ref(false)
const { markSaved } = useUnsavedGuard(() => ({ name: name.value, groups: groups.value, isDefault: isDefault.value, profiles: chosenProfiles.value }))

const copy = (gs: NavGroup[]) => gs.map((g) => ({ title: g.title, items: g.items.map((i) => ({ ...i })) }))

function show(s: SidebarDef | undefined) {
  name.value = s?.name ?? ''
  groups.value = copy(s?.groups ?? standard.value)
  isDefault.value = s?.isDefault ?? !others.value.some((x) => x.isDefault)
  chosenProfiles.value = (s?.profiles ?? []).map((x) => x.toUpperCase())
  markSaved()
}

// The standard sidebar's headings start in the words of whoever sets it up.
// From then on they are the organization's own.
const headings: Record<string, string> = { Objects: 'nav.group.objects', Plugins: 'nav.group.plugins', Analyze: 'nav.group.analyze' } // not words: matched to the server's

async function load() {
  error.value = ''
  saved.value = ''
  try {
    const [list, p, o] = await Promise.all([
      api.get<SidebarDef[]>('/admin/sidebars'),
      api.get<{ id: string; name: string }[]>('/admin/profiles'),
      api.get<{ options: SidebarOption[]; standard: NavGroup[] }>('/admin/sidebar-options'),
    ])
    profiles.value = p
    allOptions.value = o.options
    standard.value = o.standard.map((g) => ({ ...g, title: headings[g.title] ? t(headings[g.title]) : g.title }))
    others.value = list.filter((x) => x.id !== id.value)
    const mine = list.find((x) => x.id === id.value)
    if (id.value && !mine) { error.value = t('sidebarBuilder.sidebarNotFound'); return }
    show(mine)
  } catch (e) {
    error.value = (e as Error).message
  }
}

// ----- who sees it -----
const same = (a: string, b: string) => a.toUpperCase() === b.toUpperCase()
const holder = (profile: string) => others.value.find((s) => s.profiles.some((x) => same(x, profile)))
function toggleProfile(profile: string, on: boolean) {
  const p = profile.toUpperCase()
  chosenProfiles.value = on ? [...chosenProfiles.value, p] : chosenProfiles.value.filter((x) => x !== p)
}
const otherDefault = computed(() => others.value.find((s) => s.isDefault))
// The profiles whose people will see it: the chosen ones, or every profile
// for the default (it may reach any profile without a sidebar of its own).
const audience = computed(() => (isDefault.value ? profiles.value.map((p) => p.id.toUpperCase()) : chosenProfiles.value))
const profileName = (pid: string) => profiles.value.find((p) => same(p.id, pid))?.name ?? t('sidebarBuilder.unknownProfile')

// ----- what each link names -----
// Offered: what at least one of its profiles can open, or everything while
// nobody is chosen yet.
const options = computed(() =>
  audience.value.length ? allOptions.value.filter((o) => o.profiles.some((p) => audience.value.includes(p.toUpperCase()))) : allOptions.value,
)
const optionFor = (item: NavItem) => allOptions.value.find((o) => sameItem(o, item))
const labelOf = (item: NavItem) => {
  if (item.type === 'link') return item.title ?? item.ref
  const o = optionFor(item)
  return o && navLabel(o)
}
// The profiles that will see the sidebar but can't open this link.
function shutOut(item: NavItem): string {
  const o = optionFor(item)
  if (item.type === 'link' || !o || !audience.value.length) return ''
  const missing = audience.value.filter((p) => !o.profiles.some((x) => same(x, p)))
  if (!missing.length) return ''
  if (missing.length === audience.value.length) return t('sidebarBuilder.noneOfItsProfilesCan')
  return missing.length > 3 ? t('sidebarBuilder.hiddenFromProfiles', { count: missing.length }) : t('sidebarBuilder.hiddenFrom', { profileName: missing.map(profileName).join(', ') })
}
// Whether some profile that sees the sidebar can open the link.
const opens = (item: NavItem) => item.type === 'link' || options.value.some((o) => sameItem(o, item))
const placed = (o: { type: string; ref: string }) => groups.value.some((g) => g.items.some((i) => sameItem(i, o)))
const hidden = computed(() => options.value.filter((o) => !placed(o)))
const addableTypes: NavItemType[] = ['object', 'view', 'dashboard', 'form', 'help', 'screen', 'page', 'link']
const typesOffered = computed(() => addableTypes.filter((t) => t === 'link' || options.value.some((o) => o.type === t)))

// ----- editing -----
function moveGroup(g: number, by: number) { groups.value = moved(groups.value, g, g + by) }
function removeGroup(g: number) { groups.value.splice(g, 1) }
function addGroup() { groups.value.push({ title: t('sidebarBuilder.newGroup'), items: [] }) }
function moveItem(g: number, i: number, by: number) { groups.value[g].items = moved(groups.value[g].items, i, i + by) }
function moveToGroup(g: number, i: number, to: number) {
  const [item] = groups.value[g].items.splice(i, 1)
  groups.value[to].items.push(item)
}
function removeItem(g: number, i: number) { groups.value[g].items.splice(i, 1) }
// The standard sidebar, less what none of its profiles can open.
function startFromStandard() {
  if (groups.value.length && !confirm(t('sidebarBuilder.replaceTheseGroupsWith'))) return
  groups.value = copy(standard.value)
    .map((g) => ({ ...g, items: g.items.filter(opens) }))
    .filter((g) => g.items.length)
}

const adding = ref<{ group: number; type: NavItemType; ref: string; title: string; url: string } | null>(null)
function startAdd(group: number) { adding.value = { group, type: typesOffered.value[0] ?? 'link', ref: '', title: '', url: '' } }
const addChoices = computed(() => (adding.value ? hidden.value.filter((o) => o.type === adding.value!.type) : []))
const linkOK = computed(() => !!adding.value && /^https?:\/\/[^\s/]+/i.test(adding.value.url.trim()) && !!adding.value.title.trim())
function add() {
  const a = adding.value
  if (!a) return
  if (a.type === 'link') {
    if (!linkOK.value) return
    groups.value[a.group].items.push({ type: 'link', ref: a.url.trim(), title: a.title.trim() })
  } else if (a.ref) {
    groups.value[a.group].items.push({ type: a.type, ref: a.ref })
  }
  adding.value = null
}
function addHidden(o: SidebarOption) {
  if (!groups.value.length) groups.value.push({ title: '', items: [] })
  groups.value[groups.value.length - 1].items.push({ type: o.type, ref: o.ref })
}

function body() {
  return {
    name: name.value.trim(),
    isDefault: isDefault.value,
    profiles: chosenProfiles.value,
    groups: groups.value.map((g) => ({
      title: g.title.trim(),
      items: g.items.map((i) => ({ type: i.type, ref: i.ref, ...(i.title?.trim() ? { title: i.title.trim() } : {}) })),
    })),
  }
}

async function save() {
  busy.value = true
  error.value = ''
  saved.value = ''
  try {
    const out = id.value
      ? await api.patch<SidebarDef>(`/admin/sidebars/${id.value}`, body())
      : await api.post<SidebarDef>('/admin/sidebars', body())
    show(out)
    saved.value = t('sidebarBuilder.savedItsPeopleSee')
    refreshNav()
    if (!id.value) router.replace(`/admin/sidebars/${out.id}`)
  } catch (e) {
    error.value = (e as Error).message
  } finally {
    busy.value = false
  }
}

async function destroy() {
  if (!confirm(t('sidebarBuilder.deleteTheSidebarIts', { name: name.value }))) return
  try {
    await api.del(`/admin/sidebars/${id.value}`)
    markSaved()
    refreshNav()
    router.push('/admin/sidebars')
  } catch (e) {
    error.value = (e as Error).message
  }
}

onMounted(load)
watch(id, (now, before) => { if (before && now !== before) load() })
</script>

<template>
  <div class="page-header">
    <h1>{{ id ? t('sidebarBuilder.editSidebar') : t('sidebarBuilder.newSidebar') }}</h1>
    <div class="btn-row">
      <router-link class="btn btn-outline-secondary" to="/admin/sidebars">{{ t('sidebarBuilder.sidebars') }}</router-link>
      <button v-if="id" class="btn btn-outline-danger" :disabled="busy" @click="destroy">{{ t('sidebarBuilder.delete') }}</button>
      <button class="btn btn-primary" :disabled="busy" @click="save">{{ busy ? t('sidebarBuilder.saving') : t('sidebarBuilder.save') }}</button>
    </div>
  </div>
  <div v-if="error" class="alert alert-danger" role="alert">{{ error }}</div>
  <div v-if="saved" class="alert alert-success" role="status">{{ saved }}</div>

  <div class="card"><div class="card-body">
    <div class="grid cols-2">
      <div class="field">
        <label for="sidebar-name">{{ t('sidebarBuilder.name') }}</label>
        <input id="sidebar-name" v-model="name" class="form-control" :placeholder="t('sidebarBuilder.programStaff')" />
      </div>
    </div>
    <div class="field">
      <label>
        {{ t('sidebarBuilder.whoSeesIt') }}
        <HelpTip :text="t('sidebarBuilder.eachProfileHasOne')" :label="t('sidebarBuilder.helpForWhoSees')" />
      </label>
      <div class="form-check">
        <input id="sidebar-default" v-model="isDefault" class="form-check-input" type="checkbox" />
        <label class="form-check-label" for="sidebar-default">
          {{ t('sidebarBuilder.theDefaultForEveryone') }}
          <span v-if="isDefault && otherDefault" class="muted">{{ t('sidebarBuilder.insteadOf', { name: otherDefault.name }) }}</span>
        </label>
      </div>
      <div v-for="p in profiles" :key="p.id" class="form-check">
        <input
          :id="`sidebar-profile-${p.id}`" class="form-check-input" type="checkbox"
          :checked="chosenProfiles.includes(p.id.toUpperCase())" @change="toggleProfile(p.id, ($event.target as HTMLInputElement).checked)"
        />
        <label class="form-check-label" :for="`sidebar-profile-${p.id}`">
          {{ p.name }}
          <span v-if="holder(p.id)" class="muted">
            ({{ chosenProfiles.includes(p.id.toUpperCase()) ? t('sidebarBuilder.movesHereFrom') : 'uses' }} {{ holder(p.id)!.name }})
          </span>
        </label>
      </div>
    </div>
  </div></div>

  <div class="section-title nav-title">
    {{ t('sidebarBuilder.groups') }}
    <button class="btn btn-sm btn-outline-secondary" type="button" @click="startFromStandard">{{ t('sidebarBuilder.startFromTheStandard') }}</button>
  </div>
<div class="nav-builder">
    <div class="nav-groups">
      <div v-for="(group, g) in groups" :key="g" class="card nav-group"><div class="card-body">
        <div class="nav-group-head">
          <input v-model="group.title" class="form-control" :placeholder="t('sidebarBuilder.noHeading')" :aria-label="t('sidebarBuilder.headingForGroup', { g: g + 1 })" />
          <button class="btn btn-sm icon-button" type="button" :disabled="g === 0" :title="t('sidebarBuilder.moveGroupUp')" :aria-label="t('sidebarBuilder.moveGroupUp')" @click="moveGroup(g, -1)">↑</button>
          <button class="btn btn-sm icon-button" type="button" :disabled="g === groups.length - 1" :title="t('sidebarBuilder.moveGroupDown')" :aria-label="t('sidebarBuilder.moveGroupDown')" @click="moveGroup(g, 1)">↓</button>
          <button class="btn btn-sm icon-button" type="button" :title="t('sidebarBuilder.removeGroup')" :aria-label="t('sidebarBuilder.removeGroup')" @click="removeGroup(g)">✕</button>
        </div>

        <div v-for="(item, i) in group.items" :key="`${item.type}:${item.ref}`" class="nav-row">
          <div class="nav-row-name">
            <strong>{{ labelOf(item) ?? t('sidebarBuilder.noneOfItsProfiles') }}</strong>
            <span class="muted">{{ navTypeLabels[item.type] }}</span>
            <span v-if="shutOut(item)" class="nav-note">{{ shutOut(item) }}</span>
          </div>
          <input
            v-if="item.type !== 'link'" v-model="item.title" maxlength="200" class="form-control form-control-sm nav-row-title"
            :placeholder="t('sidebarBuilder.titleOptional')" :aria-label="t('sidebarBuilder.titleFor', { item: labelOf(item) ?? 'link' })"
          />
          <input v-else v-model="item.ref" maxlength="2000" class="form-control form-control-sm nav-row-title" :aria-label="t('sidebarBuilder.webAddress')" />
          <div class="nav-row-tools">
            <button class="btn btn-sm icon-button" type="button" :disabled="i === 0" :title="t('sidebarBuilder.moveUp')" :aria-label="t('sidebarBuilder.moveUp')" @click="moveItem(g, i, -1)">↑</button>
            <button class="btn btn-sm icon-button" type="button" :disabled="i === group.items.length - 1" :title="t('sidebarBuilder.moveDown')" :aria-label="t('sidebarBuilder.moveDown')" @click="moveItem(g, i, 1)">↓</button>
            <select
              v-if="groups.length > 1" class="form-select form-select-sm" :aria-label="t('sidebarBuilder.moveToAnotherGroup')" :value="''"
              @change="moveToGroup(g, i, Number(($event.target as HTMLSelectElement).value))"
            >
              <option value="" disabled>{{ t('sidebarBuilder.moveTo') }}</option>
              <option v-for="(other, o) in groups" v-show="o !== g" :key="o" :value="o">{{ other.title || t('sidebarBuilder.group', { o: o + 1 }) }}</option>
            </select>
            <button class="btn btn-sm icon-button" type="button" :title="t('sidebarBuilder.hideIt')" :aria-label="t('sidebarBuilder.remove')" @click="removeItem(g, i)">✕</button>
          </div>
        </div>
        <p v-if="!group.items.length" class="muted small">{{ t('sidebarBuilder.emptyGroupsDontShow') }}</p>

        <div v-if="adding?.group === g" class="nav-adding">
          <select v-model="adding.type" class="form-select form-select-sm" :aria-label="t('sidebarBuilder.whatToAdd')" @change="adding!.ref = ''">
            <option v-for="t in typesOffered" :key="t" :value="t">{{ navTypeLabels[t] }}</option>
          </select>
          <template v-if="adding.type === 'link'">
            <input v-model="adding.title" maxlength="200" class="form-control form-control-sm" :placeholder="t('sidebarBuilder.titleSuchAsStaff')" :aria-label="t('sidebarBuilder.linkTitle')" />
            <input v-model="adding.url" class="form-control form-control-sm" placeholder="https://" :aria-label="t('sidebarBuilder.webAddress')" />
          </template>
          <select v-else v-model="adding.ref" class="form-select form-select-sm" :aria-label="t('sidebarBuilder.which', { toLowerCase: navTypeLabels[adding.type].toLowerCase() })">
            <option value="" disabled>{{ addChoices.length ? t('sidebarBuilder.choose') : t('sidebarBuilder.allOfThemAre') }}</option>
            <option v-for="o in addChoices" :key="o.ref" :value="o.ref">{{ navLabel(o) }}</option>
          </select>
          <div class="btn-row">
            <button class="btn btn-sm btn-primary" type="button" :disabled="adding.type === 'link' ? !linkOK : !adding.ref" @click="add">{{ t('sidebarBuilder.add') }}</button>
            <button class="btn btn-sm btn-outline-secondary" type="button" @click="adding = null">{{ t('sidebarBuilder.cancel') }}</button>
          </div>
        </div>
        <button v-else class="btn btn-sm btn-outline-secondary" type="button" @click="startAdd(g)">{{ t('sidebarBuilder.addALink') }}</button>
      </div></div>
      <button class="btn btn-outline-secondary" type="button" @click="addGroup">{{ t('sidebarBuilder.addAGroup') }}</button>
    </div>

    <div class="nav-side">
      <div class="card"><div class="card-body">
        <div class="section-title">
          {{ t('sidebarBuilder.notInTheSidebar') }}
          <HelpTip
            :text="t('sidebarBuilder.everythingItsProfilesCan')"
            :label="t('sidebarBuilder.helpForWhatIs')"
          />
        </div>
        <p v-if="!hidden.length" class="muted small">{{ t('sidebarBuilder.everythingItsProfilesCanOpen') }}</p>
        <ul class="nav-hidden-list">
          <li v-for="o in hidden" :key="`${o.type}:${o.ref}`">
            <span>{{ navLabel(o) }} <span class="muted">· {{ navTypeLabels[o.type] }}</span></span>
            <button class="btn btn-sm btn-outline-secondary" type="button" :aria-label="t('sidebarBuilder.add2', { title: navLabel(o) })" @click="addHidden(o)">{{ t('sidebarBuilder.add') }}</button>
          </li>
        </ul>
      </div></div>
    </div>
  </div>
</template>

<style scoped>
.nav-builder { display: grid; grid-template-columns: minmax(0, 2fr) minmax(0, 1fr); gap: 24px; align-items: start; }
.nav-groups { display: flex; flex-direction: column; gap: 16px; align-items: flex-start; }
.nav-group { width: 100%; margin-bottom: 0; }
.nav-group .card-body { display: flex; flex-direction: column; gap: 8px; align-items: flex-start; }
.nav-group-head { display: flex; gap: 4px; align-items: center; width: 100%; }
.nav-group-head input { font-weight: 600; max-width: 320px; margin-right: auto; }
.nav-row { display: flex; flex-wrap: wrap; gap: 8px; align-items: center; width: 100%; padding: 6px 0; border-top: 1px solid var(--border); }
.nav-row-name { display: flex; flex-direction: column; min-width: 160px; flex: 1; }
.nav-row-name .muted { font-size: 12px; }
.nav-row-title { max-width: 220px; }
.nav-row-tools { display: flex; gap: 2px; align-items: center; }
.nav-row-tools select { width: auto; margin: 0 4px; }
.nav-row-tools .btn, .nav-group-head .btn { border-color: transparent; }
.nav-row-tools .btn:disabled, .nav-group-head .btn:disabled { opacity: 0.3; }
.nav-adding { display: flex; flex-direction: column; gap: 6px; width: 100%; max-width: 360px; }
.nav-hidden-list { list-style: none; padding: 0; margin: 0; }
.nav-hidden-list li { display: flex; justify-content: space-between; align-items: center; gap: 8px; padding: 6px 0; border-top: 1px solid var(--border); }
.small { font-size: 13px; margin: 0; }
.nav-note { font-size: 12px; color: var(--bs-warning-text-emphasis); }
.nav-title { display: flex; align-items: center; justify-content: space-between; gap: 8px; }
@media (max-width: 900px) { .nav-builder { grid-template-columns: minmax(0, 1fr); } }
</style>
