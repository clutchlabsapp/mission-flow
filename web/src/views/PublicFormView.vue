<script setup lang="ts">
import { computed } from 'vue'
import { useRoute } from 'vue-router'
import PublicForm from '../components/PublicForm.vue'
import { readPrefill } from '../forms'
import { branding, logoUrl } from '../theme'

// A form's own page, outside the app's navigation and needing no sign-in.
// The link can prefill it: ?entry= and a JSON object of answers by
// question name, with a list of rows for a repeating question.
const route = useRoute()
const slug = computed(() => String(route.params.slug))
const prefill = computed(() => readPrefill(route.query.entry))
// Coming back from paying: which payment, and whether they left without.
const payment = computed(() => (typeof route.query.payment === 'string' ? route.query.payment : undefined))
const cancelled = computed(() => route.query.cancelled === '1')

function named(form: { title: string }) {
  document.title = form.title
}
</script>

<template>
  <div class="public-form">
    <img :src="logoUrl('page')" :alt="branding.appName" class="login-logo" :class="{ 'default-logo': !branding.hasLogo }" />
    <PublicForm :slug="slug" :prefill="prefill" :payment="payment" :cancelled="cancelled" @loaded="named" />
  </div>
</template>

<style scoped>
.public-form { max-width: 680px; margin: 6vh auto; padding: 0 16px; }
</style>
