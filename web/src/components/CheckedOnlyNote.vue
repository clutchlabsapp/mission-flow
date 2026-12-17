<script setup lang="ts">
/// Shown when a view works out calculated fields and more records matched
/// than the server reads to do it: the answer leaves some out.
defineProps<{ checked: number }>()
</script>

<template>
  <div class="alert alert-warning" role="status">
    These results are incomplete. This view filters, sorts, groups or totals a calculated field, so only the
    first {{ checked.toLocaleString() }} matching records were checked. Add a filter on a regular field to narrow it down.
  </div>
</template>
