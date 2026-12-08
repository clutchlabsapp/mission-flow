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

function named(form: { title: string }) {
  document.title = form.title
}
</script>

<template>
  <div class="public-form">
    <img v-if="logoUrl()" :src="logoUrl()!" :alt="branding.appName" class="login-logo" />
    <PublicForm :slug="slug" :prefill="prefill" @loaded="named" />
  </div>
</template>

<style scoped>
.public-form { max-width: 680px; margin: 6vh auto; padding: 0 16px; }
</style>
