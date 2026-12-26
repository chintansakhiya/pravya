<script setup lang="ts">
import type { Labor } from '~/types/erp'

const props = defineProps<{ labor?: Labor }>()
const emit = defineEmits<{ saved: [], close: [] }>()
const { notify } = useNotice()
const { confirm } = useConfirm()
const { saving, problem, save } = useSave()

const old = props.labor
const form = reactive({
  name: old?.name ?? '',
  phone: old?.phone ?? '',
  rate: old?.daily_rate_paise ? paiseText(old.daily_rate_paise) : '',
})

function submit() {
  return save(async () => {
    const rate = form.rate.trim() ? toPaise(form.rate) : 0
    if (rate === null) throw new Error('Enter the daily rate as an amount, like 500 or 512.50.')
    await api(old ? `/labors/${old.id}` : '/labors', old ? 'PUT' : 'POST', { name: form.name, phone: form.phone, daily_rate_paise: rate })
    notify('Labor saved')
    emit('saved')
    emit('close')
  })
}

async function removeLabor() {
  if (!old || !await confirm(`Delete ${old.name}?`, 'The profile and any KYC details are removed. This can\'t be undone.', 'Delete labor')) return
  await save(async () => {
    await api(`/labors/${old.id}`, 'DELETE')
    notify('Labor deleted')
    emit('saved')
    emit('close')
  })
}
</script>

<template>
  <SidePanel :title="old ? 'Edit labor' : 'Add labor'" @close="emit('close')">
    <form class="form" @submit.prevent="submit">
      <label class="field"><span>Name</span><input v-model="form.name" required maxlength="100" autocomplete="off"></label>
      <label class="field"><span>Phone</span><input v-model="form.phone" type="tel" maxlength="15" autocomplete="off"></label>
      <MoneyField v-model="form.rate" label="Daily rate" :hint="old ? 'A new rate applies to work logged from now on.' : 'Leave empty if this labor only does piece work.'" />
      <p v-if="problem" class="problem" role="alert">{{ problem }}</p>
      <div class="actions">
        <button class="btn main" :disabled="saving">Save labor</button>
        <button v-if="old" type="button" class="btn danger" :disabled="saving" @click="removeLabor">Delete labor</button>
      </div>
    </form>
  </SidePanel>
</template>
