<script setup lang="ts">
const { question } = useConfirm()
const dialog = useTemplateRef('dialog')

watch(question, async (now) => {
  await nextTick()
  if (now) dialog.value?.showModal()
  else dialog.value?.close()
})
</script>

<template>
  <dialog ref="dialog" class="confirm" aria-labelledby="confirm-title" @cancel.prevent="question?.answer(false)">
    <template v-if="question">
      <h2 id="confirm-title">{{ question.title }}</h2>
      <p>{{ question.detail }}</p>
      <div class="actions">
        <button type="button" class="btn" @click="question.answer(false)">Keep it</button>
        <button type="button" class="btn danger" @click="question.answer(true)">{{ question.action }}</button>
      </div>
    </template>
  </dialog>
</template>

<style scoped>
.confirm { width: min(26rem, calc(100vw - 2rem)); padding: 1.5rem; border: 0; border-top: 5px solid var(--cloth); color: var(--ink); }
.confirm::backdrop { background: rgb(20 38 47 / .45); }
p { margin: .6rem 0 1.4rem; }
</style>
