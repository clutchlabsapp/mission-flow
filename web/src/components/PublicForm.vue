<script setup lang="ts">
import { computed, reactive, ref, watch } from 'vue'
import { api, type ApiError } from '../api'
import FormFields from './FormFields.vue'
import { prefilledRows, workForm, type PaymentStatus, type Prefill, type PublicForm, type Related } from '../forms'
import { followRelated } from '../related'
import { lookupsPicked } from '../lookups'
import type { LookupChoices } from '../types'
import { t } from '../i18n'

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
  if (from?.type === 'formula' && !p.minimum && worked.value.values[from.apiName] === 0) return t('publicForm.theresNothingToPay')
  const what = p.amount ? `${p.amount} ${p.currency}`
    : from?.type === 'formula' && visible.value.has(from.apiName) ? t('publicForm.theAmountUnderIn', { label: from.label, currency: p.currency })
      : from?.type === 'formula' ? t('publicForm.theAmountWorkedOut', { currency: p.currency })
        : t('publicForm.theAmountYouEnter', { currency: p.currency })
  return t('publicForm.onceYouSendThis', { what, description: p.description })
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
  if (!lookupsPicked(root.value)) {
    error.value = t('publicForm.pleaseCheckTheAnswers')
    return
  }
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
    thanks.value = reply.message || t('formBuilder.thankYouYourEntry')
    // The thanks replaces the form, so bring its top into view: on another
    // site the form may sit anywhere down the page.
    if (root.value && root.value.getBoundingClientRect().top < 0) root.value.scrollIntoView({ block: 'start' })
  } catch (e) {
    const apiError = e as ApiError
    error.value = apiError.fieldErrors?.length ? t('publicForm.pleaseCheckTheAnswers') : apiError.message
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
        ? t('publicForm.youLeftThePayment')
        : t('publicForm.yourPaymentIsntFinished')
    case 'mismatch':
      return t('publicForm.weCouldntConfirmYour')
    case 'refunded':
      return t('publicForm.thisPaymentWasRefunded')
    default:
      return t('publicForm.thePaymentDidntGo')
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
        <h1>{{ t('publicForm.paidThankYou') }}</h1>
        <p class="thanks">{{ t('publicForm.for', { amount: paid.amount, currency: paid.currency, description: paid.description, message: paid.message || t('formBuilder.thankYouYourEntry') }) }}</p>
      </template>
      <template v-else>
        <h1>{{ paid.description }}</h1>
        <p class="thanks">{{ unpaid(paid) }}</p>
        <div class="btn-row">
          <a v-if="paid.redirectUrl" class="btn btn-primary" :href="paid.redirectUrl">{{ t('publicForm.finishPaying') }}</a>
          <button v-if="paid.status === 'pending' || paid.status === 'created'" class="btn btn-outline-secondary" type="button" @click="load">{{ t('publicForm.checkAgain') }}</button>
          <button v-else-if="paid.status !== 'mismatch'" class="btn btn-outline-secondary" type="button" @click="again">{{ t('publicForm.startAgain') }}</button>
        </div>
      </template>
    </div>
    <div v-else-if="thanks" class="card card-body">
      <h1>{{ form?.title }}</h1>
      <p class="thanks">{{ thanks }}</p>
      <button class="btn btn-outline-secondary" type="button" @click="again">{{ t('publicForm.sendAnotherEntry') }}</button>
    </div>
    <form v-else-if="form" class="card" novalidate @submit.prevent="submit"><div class="card-body">
      <h1>{{ form.title }}</h1>
      <p v-if="form.description" class="muted description">{{ form.description }}</p>
      <div v-if="error" class="alert alert-danger" role="alert">{{ error }}</div>
      <FormFields :sections="form.sections" :values="values" :worked="worked" :errors="fieldErrors" :find="find" />
      <p v-if="willPay" class="muted will-pay">{{ willPay }}</p>
      <button class="btn btn-primary" type="submit" :disabled="busy || leaving">
        {{ leaving ? t('publicForm.takingYouToThe') : busy ? t('publicForm.sending') : form.submitLabel || t('publicForm.submit') }}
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
