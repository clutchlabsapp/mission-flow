<script setup lang="ts">
import { computed, reactive, ref, watch } from 'vue'
import { api, type ApiError } from '../api'
import FormFields from './FormFields.vue'
import { prefilledRows, workForm, type PaymentStatus, type Prefill, type PublicForm, type Related } from '../forms'
import { followRelated } from '../related'
import type { LookupChoices } from '../types'

// A form anyone can fill in, with no sign-in: on its own page, or embedded
// on another site. Calculations update as people type; the server works
// them out again when the entry is sent. A prefill counts as a default,
// apart from prefilled rows, which start as the rows to edit. A form with a
// payment sends the person to the payment service once their entry is
// saved; they come back with ?payment= naming it, to see how it went.
const props = defineProps<{ slug: string; prefill: Prefill; payment?: string; cancelled?: boolean }>()
const emit = defineEmits<{ loaded: [form: PublicForm] }>()

const root = ref<HTMLElement | null>(null)
const form = ref<PublicForm | null>(null)
const values = ref<Record<string, unknown>>({})
const fieldErrors = ref<Record<string, string>>({})
const error = ref('')
const closed = ref('')
const thanks = ref('')
const busy = ref(false)
const paid = ref<PaymentStatus | null>(null)
const leaving = ref(false)

/** What the person will pay, said before they send the form. */
const willPay = computed(() => {
  const p = form.value?.payment
  if (!p) return ''
  const from = questions.value.find((q) => q.apiName === p.amountQuestion)
  if (from?.type === 'formula' && !p.minimum && worked.value.values[from.apiName] === 0) return 'There\'s nothing to pay.'
  const what = p.amount ? `${p.amount} ${p.currency}`
    : from?.type === 'formula' && visible.value.has(from.apiName) ? `the amount under “${from.label}”, in ${p.currency}`
      : from?.type === 'formula' ? `the amount worked out from your answers, in ${p.currency}`
        : `the amount you enter, in ${p.currency}`
  return `Once you send this, you'll go to a secure page to pay ${what} for ${p.description}.`
})

const questions = computed(() => form.value?.sections.flatMap((s) => s.fields) ?? [])
/** What lookups let formulas read of the records picked, as their
 *  choices carry it. */
const related = reactive<Related>({})
const worked = computed(() => workForm(questions.value, values.value, props.prefill, related))
const visible = computed(() => worked.value.visible)

/** A lookup offers what the server says, given the answers so far. */
const find = followRelated(related, () => questions.value, () => worked.value, (question, search, row = 0, id) =>
  api.post<LookupChoices>(`/forms/${props.slug}/lookup/${question}`, { values: values.value, prefill: props.prefill, search, row, id }))

async function load() {
  form.value = null
  paid.value = null
  closed.value = thanks.value = error.value = ''
  try {
    if (props.payment) {
      paid.value = await api.get<PaymentStatus>(`/forms/${props.slug}/payments/${props.payment}`)
      return
    }
    form.value = await api.get<PublicForm>(`/forms/${props.slug}`)
    // Defaults are shown, not filled in, so a calculated one can follow
    // the other answers until something is typed.
    const start: Record<string, unknown> = {}
    for (const q of form.value.sections.flatMap((s) => s.fields)) {
      const rows = q.type === 'repeat' ? prefilledRows(props.prefill, q.apiName) : null
      if (rows) start[q.apiName] = rows.map((row) => ({ ...row }))
    }
    values.value = start
    emit('loaded', form.value)
  } catch (e) {
    closed.value = (e as Error).message
  }
}

async function submit() {
  busy.value = true
  error.value = ''
  fieldErrors.value = {}
  // Only what is asked is sent; the server ignores anything else anyway.
  const sent: Record<string, unknown> = {}
  for (const q of questions.value) {
    // A question never touched is left out, so it takes its default.
    if (visible.value.has(q.apiName) && values.value[q.apiName] !== undefined) sent[q.apiName] = values.value[q.apiName]
  }
  try {
    const reply = await api.post<{ message: string; payment?: { redirectUrl: string } }>(
      `/forms/${props.slug}/submit`, { values: sent, prefill: props.prefill })
    if (reply.payment) {
      leaving.value = true
      window.location.assign(reply.payment.redirectUrl)
      return
    }
    thanks.value = reply.message
    // The thanks replaces the form, so bring its top into view: on another
    // site the form may sit anywhere down the page.
    if (root.value && root.value.getBoundingClientRect().top < 0) root.value.scrollIntoView({ block: 'start' })
  } catch (e) {
    const apiError = e as ApiError
    error.value = apiError.fieldErrors?.length ? 'Please check the answers marked below.' : apiError.message
    for (const item of apiError.fieldErrors ?? []) {
      if (item.field && visible.value.has(item.field)) fieldErrors.value[item.field] = item.message
      else error.value = item.message
    }
  } finally {
    busy.value = false
  }
}

function again() {
  thanks.value = ''
  if (props.payment) {
    // Start over on the form itself, without the payment in the address.
    window.location.assign(window.location.pathname)
    return
  }
  load()
}

/** In words, a payment that didn't complete. */
function unpaid(p: PaymentStatus): string {
  switch (p.status) {
    case 'pending':
    case 'created':
      return props.cancelled
        ? 'You left the payment page before paying. Your entry is saved, but it isn\'t paid yet.'
        : 'Your payment isn\'t finished yet. If you just paid, it can take a minute to come through.'
    case 'mismatch':
      return 'We couldn\'t confirm your payment. Your entry is saved, and we\'ll be in touch.'
    case 'refunded':
      return 'This payment was refunded.'
    default:
      return 'The payment didn\'t go through, so nothing was charged. Your entry is saved; you can send it again to pay.'
  }
}

watch(() => props.slug, load, { immediate: true })
</script>

<template>
  <div ref="root" class="mf-form">
    <div v-if="closed" class="card card-body">
      <h1>{{ closed }}</h1>
    </div>
    <div v-else-if="paid" class="card card-body">
      <template v-if="paid.status === 'completed'">
        <h1>Paid, thank you</h1>
        <p class="thanks">{{ paid.amount }} {{ paid.currency }} for {{ paid.description }}.
{{ paid.message }}</p>
      </template>
      <template v-else>
        <h1>{{ paid.description }}</h1>
        <p class="thanks">{{ unpaid(paid) }}</p>
        <div class="btn-row">
          <a v-if="paid.redirectUrl" class="btn btn-primary" :href="paid.redirectUrl">Finish paying</a>
          <button v-if="paid.status === 'pending' || paid.status === 'created'" class="btn btn-outline-secondary" type="button" @click="load">Check again</button>
          <button v-else-if="paid.status !== 'mismatch'" class="btn btn-outline-secondary" type="button" @click="again">Start again</button>
        </div>
      </template>
    </div>
    <div v-else-if="thanks" class="card card-body">
      <h1>{{ form?.title }}</h1>
      <p class="thanks">{{ thanks }}</p>
      <button class="btn btn-outline-secondary" type="button" @click="again">Send another entry</button>
    </div>
    <form v-else-if="form" class="card" novalidate @submit.prevent="submit"><div class="card-body">
      <h1>{{ form.title }}</h1>
      <p v-if="form.description" class="muted description">{{ form.description }}</p>
      <div v-if="error" class="alert alert-danger" role="alert">{{ error }}</div>
      <FormFields :sections="form.sections" :values="values" :worked="worked" :errors="fieldErrors" :find="find" />
      <p v-if="willPay" class="muted will-pay">{{ willPay }}</p>
      <button class="btn btn-primary" type="submit" :disabled="busy || leaving">
        {{ leaving ? 'Taking you to the payment page…' : busy ? 'Sending…' : form.submitLabel || 'Submit' }}
      </button>
    </div></form>
  </div>
</template>

<style scoped>
.mf-form h1 { font-size: 24px; margin-bottom: 8px; }
.description { white-space: pre-line; margin-bottom: 20px; }
.thanks { white-space: pre-line; font-size: 17px; margin: 12px 0 20px; }
.will-pay { margin: 4px 0 12px; }
</style>
