<script setup lang="ts">
defineProps<{ label: string, hint?: string }>()
const text = defineModel<string>({ required: true })
</script>

<template>
  <label class="field">
    <span>{{ label }}</span>
    <span class="money"><input v-model="text" inputmode="decimal" autocomplete="off"></span>
    <small v-if="hint">{{ hint }}</small>
  </label>
</template>

<style scoped>
.money { font-weight: 400; }
</style>
