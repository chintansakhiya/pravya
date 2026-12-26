<script setup lang="ts">
import type { Kyc, KycStatus } from '~/types/erp'

const props = defineProps<{ labor: KycStatus }>()
const emit = defineEmits<{ saved: [], close: [] }>()
const { notify } = useNotice()
const { saving, problem, save } = useSave()

const form = reactive({ name: props.labor.aadhaar_name ?? '', number: '' })
const file = ref<File | null>(null)
const loading = ref(!!props.labor.aadhaar_name)
const grouped = (n: string) => n.replace(/\D/g, '').slice(0, 12).replace(/(\d{4})(?=\d)/g, '$1 ')

// The list only holds the last 4 digits, so the full number is fetched to edit it
onMounted(async () => {
  if (!loading.value) return
  try {
    const kyc = await api<Kyc>(`/labors/${props.labor.labor_id}/kyc`)
    Object.assign(form, { name: kyc.aadhaar_name, number: grouped(kyc.aadhaar_number) })
  }
  catch (err) {
    problem.value = errorText(err)
  }
  loading.value = false
})

function pick(event: Event) {
  file.value = (event.target as HTMLInputElement).files?.[0] ?? null
  problem.value = file.value && file.value.size > 5 * 1024 * 1024 ? 'This file is larger than 5 MB. Choose a smaller one.' : ''
}

function submit() {
  return save(async () => {
    if (form.number.replace(/\D/g, '').length !== 12) throw new Error('An Aadhaar number has 12 digits.')
    if (file.value && file.value.size > 5 * 1024 * 1024) throw new Error('This file is larger than 5 MB. Choose a smaller one.')
    const body = new FormData()
    body.append('aadhaar_name', form.name)
    body.append('aadhaar_number', form.number)
    if (file.value) body.append('aadhaar_file', file.value)
    await api(`/labors/${props.labor.labor_id}/kyc`, 'PUT', body)
    notify('KYC saved')
    emit('saved')
    emit('close')
  })
}
</script>

<template>
  <SidePanel :title="`KYC for ${labor.labor_name}`" @close="emit('close')">
    <form class="form" @submit.prevent="submit">
      <label class="field"><span>Name on Aadhaar card</span><input v-model="form.name" required maxlength="100" autocomplete="off" :disabled="loading"></label>
      <label class="field">
        <span>Aadhaar number</span>
        <input
          :value="form.number" inputmode="numeric" required maxlength="14" autocomplete="off" :disabled="loading"
          @input="form.number = grouped(($event.target as HTMLInputElement).value)"
        >
      </label>
      <label class="field">
        <span>Aadhaar card</span>
        <input type="file" accept="image/jpeg,image/png,application/pdf" @change="pick">
        <small>JPG, PNG or PDF, up to 5 MB.{{ labor.has_file ? ' Choose a file only to replace the saved card.' : '' }}</small>
      </label>
      <p v-if="problem" class="problem" role="alert">{{ problem }}</p>
      <div class="actions"><button class="btn main" :disabled="saving || loading">Save KYC</button></div>
    </form>
  </SidePanel>
</template>
