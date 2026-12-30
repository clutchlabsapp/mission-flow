<script setup lang="ts">
import { attempt } from '../attempt'
import { computed, nextTick, onMounted, ref, watch } from 'vue'
import FieldValue from './FieldValue.vue'
import { daysShown, place, rangeOf, step, today, type CalendarMode, type Placed } from '../calendar'
import { valueType, type ObjectDetail, type RecordDTO, type ViewResult } from '../types'
import { language, t } from '../i18n'
import { orgZone } from '../zone'

/// A calendar of a view's records: a day of hours, a week of seven days, or
/// a month of day boxes, in the organization's time zone. It asks for the
/// records of the days it shows, through `fetch`.
const props = withDefaults(defineProps<{
  result: ViewResult
  schema: ObjectDetail | null
  linkRecords?: boolean
  /** Runs the view with ?from= and ?to= added. */
  fetch: (extra: URLSearchParams) => Promise<ViewResult>
}>(), { linkRecords: true })

const HOUR = 44
const narrow = () => typeof window !== 'undefined' && window.matchMedia?.('(max-width: 860px)').matches
const mode = ref<CalendarMode>(narrow() ? 'day' : 'week')
const day = ref(today())
const shown = ref<ViewResult | null>(null)
const error = ref('')
const hours = ref<HTMLElement | null>(null)

const definition = computed(() => props.result.definition)
const field = computed(() => props.schema?.schema.fields.find((f) => f.apiName === definition.value.layoutField))
const timed = computed(() => valueType(field.value) === 'datetime')
const days = computed(() => daysShown(mode.value, day.value))
const title = computed(() => props.result.columns[0])

async function load() {
  error.value = ''
  const { from, to } = rangeOf(days.value, timed.value)
  await attempt(error, async () => {
    shown.value = await props.fetch(new URLSearchParams({ from, to }))
  })
}
watch(() => [days.value, props.result.definition] as const, load, { immediate: true })

const placed = computed<Map<string, Placed[]>>(() =>
  place(shown.value?.page.records ?? [], days.value, definition.value.layoutField ?? '', definition.value.endField, timed.value))

// Days are dates, so they are written as dates, with no zone of their own.
const words = (options: Intl.DateTimeFormatOptions) => new Intl.DateTimeFormat(language.inUse, { ...options, timeZone: 'UTC' })
const at = (d: string) => new Date(`${d}T00:00:00Z`)
const heading = computed(() => {
  const first = at(days.value[0])
  if (mode.value === 'day') return words({ weekday: 'long', day: 'numeric', month: 'long', year: 'numeric' }).format(first)
  if (mode.value === 'month') return words({ month: 'long', year: 'numeric' }).format(at(day.value))
  return words({ day: 'numeric', month: 'short', year: 'numeric' }).formatRange(first, at(days.value[6]))
})
const dayName = (d: string) => words({ weekday: 'short', day: 'numeric' }).format(at(d))
const weekdays = computed(() => days.value.slice(0, 7).map((d) => words({ weekday: 'short' }).format(at(d))))
const thisMonth = (d: string) => d.slice(0, 7) === day.value.slice(0, 7)
const isToday = (d: string) => d === today()

const clockTime = (minutes: number) => words({ hour: 'numeric', minute: '2-digit' }).format(new Date(Date.UTC(2000, 0, 1, 0, minutes)))
const hourLabels = Array.from({ length: 24 }, (_, h) => h)

const name = (record: RecordDTO) => String(title.value ? record.data[title.value.apiName] ?? '' : '') || record.id
const link = (record: RecordDTO) => `/o/${definition.value.objectApiName}/${record.id}`
const allDay = (d: string) => placed.value.get(d)?.filter((p) => p.allDay) ?? []
const timedOn = (d: string) => placed.value.get(d)?.filter((p) => !p.allDay) ?? []
const MONTH_ITEMS = 3

function box(p: Placed) {
  return {
    top: `${(p.start / 60) * HOUR}px`,
    height: `${Math.max(((p.end - p.start) / 60) * HOUR, 18)}px`,
    left: `${(p.lane / p.lanes) * 100}%`,
    width: `${100 / p.lanes}%`,
  }
}

function go(by: number) { day.value = step(mode.value, day.value, by) }
function openDay(d: string) { day.value = d; mode.value = 'day' }

/** The day opens at 7 am, where most days start. */
async function scrollToMorning() {
  await nextTick()
  if (hours.value) hours.value.scrollTop = 7 * HOUR
}
onMounted(scrollToMorning)
watch(mode, scrollToMorning)

const tooMany = computed(() => shown.value && shown.value.page.total > shown.value.page.records.length)
</script>

<template>
  <div class="calendar" :data-zone="orgZone">
    <div class="calendar-toolbar">
      <div class="btn-group" role="group">
        <button class="btn btn-outline-secondary" :aria-label="t('common.previous')" @click="go(-1)">‹</button>
        <button class="btn btn-outline-secondary" @click="day = today()">{{ t('viewCalendar.today') }}</button>
        <button class="btn btn-outline-secondary" :aria-label="t('common.next')" @click="go(1)">›</button>
      </div>
      <h2 class="calendar-heading" aria-live="polite">{{ heading }}</h2>
      <div class="btn-group" role="group" :aria-label="t('viewCalendar.show')">
        <button v-for="m in (['day', 'week', 'month'] as const)" :key="m" class="btn btn-outline-secondary" :class="{ active: mode === m }" :aria-pressed="mode === m" @click="mode = m">
          {{ t(`viewCalendar.${m}`) }}
        </button>
      </div>
    </div>
    <div v-if="error" class="alert alert-danger">{{ error }}</div>
    <p v-if="tooMany" class="help muted">{{ t('viewKanban.showingFirst', { count: shown!.page.records.length, total: shown!.page.total }) }}</p>

    <div v-if="mode === 'month'" class="calendar-month">
      <div v-for="w in weekdays" :key="w" class="calendar-weekday">{{ w }}</div>
      <section v-for="d in days" :key="d" class="calendar-cell" :data-day="d" :class="{ other: !thisMonth(d), today: isToday(d) }" :aria-label="dayName(d)">
        <button class="calendar-date" @click="openDay(d)">{{ Number(d.slice(8)) }}</button>
        <div v-for="p in (placed.get(d) ?? []).slice(0, MONTH_ITEMS)" :key="p.record.id" class="calendar-item">
          <span v-if="!p.allDay && !p.continued" class="muted">{{ clockTime(p.start) }}</span>
          <router-link v-if="linkRecords" :to="link(p.record)">{{ name(p.record) }}</router-link>
          <span v-else>{{ name(p.record) }}</span>
        </div>
        <button v-if="(placed.get(d)?.length ?? 0) > MONTH_ITEMS" class="btn btn-link btn-sm calendar-more" @click="openDay(d)">
          {{ t('viewCalendar.more', { count: placed.get(d)!.length - MONTH_ITEMS }) }}
        </button>
      </section>
    </div>

    <div v-else class="calendar-days" :style="{ '--days': days.length }">
      <div class="calendar-corner"></div>
      <div v-for="d in days" :key="d" class="calendar-day-name" :class="{ today: isToday(d) }">{{ dayName(d) }}</div>
      <div class="calendar-corner muted">{{ t('viewCalendar.allDay') }}</div>
      <div v-for="d in days" :key="`all${d}`" class="calendar-all-day" :data-day="d" role="group" :aria-label="`${dayName(d)} · ${t('viewCalendar.allDay')}`">
        <div v-for="p in allDay(d)" :key="p.record.id" class="calendar-item">
          <router-link v-if="linkRecords" :to="link(p.record)">{{ name(p.record) }}</router-link>
          <span v-else>{{ name(p.record) }}</span>
        </div>
      </div>
      <div v-if="timed" ref="hours" class="calendar-hours" :style="{ gridColumn: `1 / span ${days.length + 1}` }">
        <div class="calendar-hours-grid" :style="{ '--days': days.length, height: `${24 * HOUR}px` }">
          <div class="calendar-clock">
            <div v-for="h in hourLabels" :key="h" class="calendar-hour-label" :style="{ top: `${h * HOUR}px` }">{{ h ? clockTime(h * 60) : '' }}</div>
          </div>
          <section v-for="d in days" :key="`t${d}`" class="calendar-column" :data-day="d" :aria-label="dayName(d)">
            <article v-for="p in timedOn(d)" :key="p.record.id" class="calendar-event" :style="box(p)" :aria-label="`${name(p.record)} · ${clockTime(p.start)}`">
              <span class="calendar-event-time">{{ p.continued ? '…' : clockTime(p.start) }}</span>
              <router-link v-if="linkRecords" :to="link(p.record)">{{ name(p.record) }}</router-link>
              <span v-else>{{ name(p.record) }}</span>
              <div v-for="c in result.columns.slice(1, 3)" :key="c.apiName" class="calendar-event-field">
                <FieldValue :field="c" :value="p.record.data[c.apiName]" :reference="p.record.references[c.apiName]" />
              </div>
            </article>
          </section>
        </div>
      </div>
    </div>
  </div>
</template>
