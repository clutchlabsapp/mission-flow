<script setup lang="ts">
import { computed, onMounted, onUnmounted, ref } from 'vue'
import { api } from '../../api'
import HelpTip from '../../components/HelpTip.vue'
import type { JobSchedule, ScheduledJob } from '../../types'
import { heard, t } from '../../i18n'
import { asRepeat, weekdayOf, type Repeat } from '../../schedules'
import { nowIn, setZone } from '../../zone'

const jobs = ref<ScheduledJob[]>([])
const timeZone = ref('UTC')
const zoneChoice = ref('UTC')
const editing = ref<(Repeat & { id: string }) | null>(null)
const error = ref('')
const notice = ref('')

const WEEKDAYS = [t('jobs.sunday'), t('jobs.monday'), t('jobs.tuesday'), t('jobs.wednesday'), t('jobs.thursday'), t('jobs.friday'), t('jobs.saturday')]
const UNITS = [{ key: 'seconds', label: t('jobs.seconds'), seconds: 1 }, { key: 'minutes', label: t('jobs.minutes'), seconds: 60 }, { key: 'hours', label: t('jobs.hours'), seconds: 3600 }]

/** Every time zone the browser knows, with UTC first. */
const zones = computed(() => {
  const all = typeof Intl.supportedValuesOf === 'function' ? Intl.supportedValuesOf('timeZone') : []
  return ['UTC', ...all.filter((z) => z !== 'UTC')]
})
const browserZone = Intl.DateTimeFormat().resolvedOptions().timeZone

async function load() {
  try {
    const result = await api.get<{ timeZone: string; jobs: ScheduledJob[] }>('/admin/jobs')
    jobs.value = result.jobs
    if (zoneChoice.value === timeZone.value) zoneChoice.value = result.timeZone
    timeZone.value = result.timeZone
    setZone(result.timeZone)
  } catch (e) {
    error.value = (e as Error).message
  }
}

let timer: number | undefined
onMounted(() => {
  load()
  timer = window.setInterval(load, 10_000)
})
onUnmounted(() => window.clearInterval(timer))

function describe(s: JobSchedule): string {
  if (s.kind === 'repeat') {
    const count = s.count!
    const at = s.start!.slice(11)
    if (s.unit === 'days' && count === 1) return t('jobs.dailyAt', { at })
    if (s.unit === 'days' && count === 7) return t('jobs.sAt', { weekday: WEEKDAYS[weekdayOf(s.start!)], at })
    const each = t(`jobs.each.${s.unit}`, { count })
    return s.unit === 'days' ? t('jobs.eachAt', { each, at }) : t('jobs.eachFrom', { each, at })
  }
  if (s.kind === 'interval') {
    const seconds = s.seconds ?? 0
    for (const unit of [...UNITS].reverse()) {
      if (seconds % unit.seconds === 0 && seconds >= unit.seconds) {
        const n = seconds / unit.seconds
        return t(`jobs.each.${unit.key}`, { count: n })
      }
    }
    return t('jobs.each.seconds', { count: seconds })
  }
  if (s.kind === 'daily') return t('jobs.dailyAt', { at: s.at ?? '' })
  return t('jobs.sAt', { weekday: WEEKDAYS[s.weekday ?? 0], at: s.at ?? '' })
}

/** A moment in the organization's time zone. */
function when(iso: string | null): string {
  if (!iso) return ''
  try {
    return new Intl.DateTimeFormat(undefined, { dateStyle: 'medium', timeStyle: 'short', timeZone: timeZone.value }).format(new Date(iso))
  } catch {
    return iso
  }
}

function took(ms: number): string {
  return ms < 1000 ? t('jobs.underASecond') : ms < 60_000 ? `${Math.round(ms / 1000)} s` : t('jobs.min', { _000: Math.round(ms / 60_000) })
}

function replace(job: ScheduledJob) {
  jobs.value = jobs.value.map((j) => (j.id === job.id ? job : j))
}

async function act(job: ScheduledJob, run: () => Promise<ScheduledJob>, done: string) {
  error.value = ''
  notice.value = ''
  try {
    replace(await run())
    notice.value = done
  } catch (e) {
    error.value = (e as Error).message
  }
}

function runNow(job: ScheduledJob) {
  act(job, () => api.post<ScheduledJob>(`/admin/jobs/${encodeURIComponent(job.id)}/run`), t('jobs.willRunInA', { name: heard(job.name) }))
  window.setTimeout(load, 2000)
}

function setPaused(job: ScheduledJob, paused: boolean) {
  act(job, () => api.put<ScheduledJob>(`/admin/jobs/${encodeURIComponent(job.id)}`, { paused }),
    paused ? t('jobs.isPaused', { name: heard(job.name) }) : t('jobs.isRunningOnIts', { name: heard(job.name) }))
}

function edit(job: ScheduledJob) {
  editing.value = { id: job.id, ...asRepeat(job.schedule, nowIn(timeZone.value)) }
}

function saveSchedule(job: ScheduledJob) {
  const { count, unit, start } = editing.value!
  const schedule: JobSchedule = { kind: 'repeat', count, unit, start }
  act(job, () => api.put<ScheduledJob>(`/admin/jobs/${encodeURIComponent(job.id)}`, { schedule }), t('jobs.sScheduleIsSaved', { name: heard(job.name) }))
    .then(() => { if (!error.value) editing.value = null })
}

function reset(job: ScheduledJob) {
  act(job, () => api.put<ScheduledJob>(`/admin/jobs/${encodeURIComponent(job.id)}`, { reset: true }), t('jobs.isBackOnIts', { name: heard(job.name) }))
    .then(() => { if (!error.value) editing.value = null })
}

async function saveZone() {
  error.value = ''
  notice.value = ''
  try {
    await api.put('/admin/time-zone', { timeZone: zoneChoice.value })
    timeZone.value = zoneChoice.value
    notice.value = t('jobs.datesAndSchedulesNow', { zoneChoice: zoneChoice.value })
    await load()
  } catch (e) {
    error.value = (e as Error).message
  }
}
</script>

<template>
  <div class="page-header">
    <h1>
      {{ t('nav.admin.jobs') }}
      <HelpTip
        :text="t('jobs.workMissionflowAndPlugins')"
        :label="t('jobs.helpForScheduledJobs')"
      />
    </h1>
  </div>

  <div v-if="error" class="alert alert-danger">{{ error }}</div>
  <div v-if="notice" class="alert alert-primary">{{ notice }}</div>

  <div class="card"><div class="card-body">
    <label for="time-zone">
      {{ t('jobs.organizationTimeZone') }}
      <HelpTip
        :text="t('jobs.dailyAndWeeklyJobs')"
        :label="t('jobs.helpForTheTime')"
      />
    </label>
    <div class="zone-row">
      <select id="time-zone" v-model="zoneChoice" class="form-select">
        <option v-for="zone in zones" :key="zone" :value="zone">{{ zone }}</option>
      </select>
      <button class="btn btn-primary" :disabled="zoneChoice === timeZone" @click="saveZone">{{ t('jobs.saveTimeZone') }}</button>
    </div>
    <p v-if="browserZone && browserZone !== timeZone" class="muted">
      {{ t('jobs.yourComputerIsSet', { browserZone }) }}
      <button class="btn btn-link p-0 align-baseline" @click="zoneChoice = browserZone">{{ t('jobs.useIt') }}</button>
    </p>
  </div></div>

  <div class="card"><div class="card-body">
    <p v-if="jobs.length === 0" class="muted">{{ t('jobs.noJobsYet') }}</p>
    <div v-else class="table-wrap">
      <table class="table align-middle">
        <thead><tr><th>{{ t('jobs.job') }}</th><th>{{ t('jobs.runs') }}</th><th>{{ t('jobs.lastRun') }}</th><th>{{ t('jobs.nextRun') }}</th><th>{{ t('common.actions') }}</th></tr></thead>
        <tbody>
          <template v-for="job in jobs" :key="job.id">
            <tr>
              <td>
                {{ heard(job.name) }}
                <span v-if="job.source !== 'MissionFlow'" class="badge rounded-pill bg-body-secondary text-body-secondary">{{ job.source }}</span>
                <div class="muted">{{ heard(job.description) }}</div>
              </td>
              <td>
                {{ describe(job.schedule) }}
                <div v-if="job.custom" class="muted">{{ t('jobs.changedFrom', { toLowerCase: describe(job.default).toLowerCase() }) }}</div>
              </td>
              <td>
                <span v-if="job.running" class="badge rounded-pill bg-info-subtle text-info-emphasis">{{ t('jobs.running') }}</span>
                <template v-else-if="job.lastStarted">
                  {{ when(job.lastStarted) }}
                  <span v-if="job.lastStatus === 'failed'" class="badge rounded-pill bg-danger-subtle text-danger-emphasis">{{ t('common.failedStatus') }}</span>
                  <div v-if="job.lastStatus === 'failed'" class="muted error-text">{{ heard(job.lastError ?? '') }}</div>
                  <div v-else class="muted">{{ t('jobs.took', { durationMs: took(job.durationMs) }) }}</div>
                </template>
                <span v-else class="muted">{{ t('jobs.notYet') }}</span>
              </td>
              <td>
                <span v-if="job.paused" class="badge rounded-pill bg-warning-subtle text-warning-emphasis">{{ t('jobs.paused') }}</span>
                <template v-else>{{ when(job.nextRun) }}</template>
              </td>
              <td class="right">
                <div class="toolbar">
                  <button class="btn btn-outline-secondary" :disabled="job.running" @click="runNow(job)">{{ t('jobs.runNow') }}</button>
                  <button v-if="job.paused" class="btn btn-outline-secondary" @click="setPaused(job, false)">{{ t('jobs.resume') }}</button>
                  <button v-else class="btn btn-outline-secondary" @click="setPaused(job, true)">{{ t('jobs.pause') }}</button>
                  <button class="btn btn-outline-secondary" @click="edit(job)">{{ t('jobs.schedule') }}</button>
                </div>
              </td>
            </tr>
            <tr v-if="editing?.id === job.id">
              <td colspan="5">
                <form class="schedule-editor" @submit.prevent="saveSchedule(job)">
                  <span>{{ t('jobs.every') }}</span>
                  <input v-model.number="editing.count" class="form-control amount" type="number" min="1" max="10000" step="1" required :aria-label="t('jobs.howMany')" />
                  <select v-model="editing.unit" class="form-select" :aria-label="t('jobs.unit')">
                    <option value="minutes">{{ t('jobs.minutes') }}</option>
                    <option value="hours">{{ t('jobs.hours') }}</option>
                    <option value="days">{{ t('common.days') }}</option>
                  </select>
                  <label :for="`start-${job.id}`" class="start">{{ t('jobs.startingAt') }}</label>
                  <input :id="`start-${job.id}`" v-model="editing.start" class="form-control" type="datetime-local" min="2000-01-01T00:00" max="2199-12-31T23:59" required />
                  <span class="muted">{{ timeZone }}</span>
                  <button class="btn btn-primary">{{ t('common.save') }}</button>
                  <button v-if="job.custom" type="button" class="btn btn-outline-secondary" @click="reset(job)">{{ t('jobs.useItsOwnSchedule') }}</button>
                  <button type="button" class="btn btn-link" @click="editing = null">{{ t('common.cancel') }}</button>
                </form>
                <div class="muted">{{ t('jobs.startPassed') }}</div>
              </td>
            </tr>
          </template>
        </tbody>
      </table>
    </div>
  </div></div>
</template>

<style scoped>
/* The schedule keeps to the width of the screen, while the table itself
   scrolls sideways on a phone. */
.table-wrap { container-type: inline-size; }
td[colspan] > * { position: sticky; left: 10px; max-width: calc(100cqw - 20px); }
.zone-row { display: flex; gap: 8px; flex-wrap: wrap; }
.zone-row select { max-width: 320px; }
.schedule-editor { display: flex; gap: 8px; align-items: center; flex-wrap: wrap; }
.schedule-editor select, .schedule-editor input { width: auto; }
.amount { max-width: 100px; }
.start { margin: 0; }
.error-text { overflow-wrap: anywhere; max-width: 320px; }
.toolbar { justify-content: flex-end; flex-wrap: wrap; }
</style>
