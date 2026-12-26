<script setup lang="ts">
defineProps<{ error?: Error | null, loading: boolean }>()
defineEmits<{ retry: [] }>()
</script>

<template>
  <div v-if="error" class="problem" role="alert">
    <p>{{ error.message }}</p>
    <button type="button" class="btn small" @click="$emit('retry')">Try again</button>
  </div>
  <p v-else-if="loading" class="soft">Loading</p>
  <slot v-else />
</template>

<style scoped>
.btn { margin-top: .6rem; }
</style>
