<script setup lang="ts">
// A form that slides in beside the page. The native dialog keeps focus
// inside, closes on Escape and returns focus to the button that opened it.
defineProps<{ title: string, note?: string }>()
const emit = defineEmits<{ close: [] }>()

const dialog = useTemplateRef('dialog')
onMounted(() => dialog.value?.showModal())
</script>

<template>
  <dialog ref="dialog" class="panel" aria-labelledby="panel-title" @close="emit('close')">
    <header>
      <div>
        <h2 id="panel-title">{{ title }}</h2>
        <p v-if="note" class="soft">{{ note }}</p>
      </div>
      <button type="button" class="btn small" @click="dialog?.close()">Close</button>
    </header>
    <slot />
  </dialog>
</template>

<style scoped>
.panel {
  margin: 0 0 0 auto;
  width: min(29rem, 100vw);
  max-width: none;
  height: 100dvh;
  max-height: none;
  padding: 1.5rem;
  border: 0;
  border-left: 5px solid var(--cloth);
  background: var(--sheet);
  color: var(--ink);
  overflow-y: auto;
  animation: slide .18s ease-out;
}
.panel::backdrop { background: rgb(20 38 47 / .45); }
header { display: flex; justify-content: space-between; align-items: start; gap: 1rem; margin-bottom: 1.4rem; }
@keyframes slide { from { transform: translateX(2.5rem); } }
@media (max-width: 760px) { .panel { border-left: 0; border-top: 5px solid var(--cloth); padding: 1.1rem 1rem 2rem; } }
</style>
