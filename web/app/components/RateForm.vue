<script setup lang="ts">
import type { PieceRate } from '~/types/erp'

const props = defineProps<{ rate?: PieceRate, rates: PieceRate[] }>()
const emit = defineEmits<{ saved: [], close: [] }>()
const { notify } = useNotice()
const { confirm } = useConfirm()
const { saving, problem, save } = useSave()

const old = props.rate
const form = reactive({
  stage: old?.stage ?? '',
  name: old?.name ?? '',
  quality_grade: old?.quality_grade ?? '',
  rate_unit: old?.rate_unit ?? 'piece',
  amount: old ? paiseText(old.rate_payable_paise) : '',
})
const used = (key: 'stage' | 'name' | 'quality_grade') => [...new Set(props.rates.map(r => r[key]).filter(Boolean))].sort()
const units = [...new Set(['piece', 'dozen', 'set', 'kg', 'meter', ...props.rates.map(r => r.rate_unit)])]

function submit() {
  return save(async () => {
    const amount = toPaise(form.amount)
    if (!amount) throw new Error('Enter the rate as an amount above 0, like 8 or 8.50.')
    const { amount: _, ...fields } = form
    await api(old ? `/piece-rates/${old.id}` : '/piece-rates', old ? 'PUT' : 'POST', { ...fields, rate_payable_paise: amount })
    notify('Rate saved')
    emit('saved')
    emit('close')
  })
}

async function removeRate() {
  if (!old || !await confirm('Delete this rate?', `${old.stage}: ${pieceLabel({ name: old.name, grade: old.quality_grade })}. Work already logged keeps its amount.`, 'Delete rate')) return
  await save(async () => {
    await api(`/piece-rates/${old.id}`, 'DELETE')
    notify('Rate deleted')
    emit('saved')
    emit('close')
  })
}
</script>

<template>
  <SidePanel :title="old ? 'Edit rate' : 'Add rate'" @close="emit('close')">
    <form class="form" @submit.prevent="submit">
      <label class="field"><span>Stage</span><input v-model="form.stage" list="rate-stages" required maxlength="100" autocomplete="off"></label>
      <label class="field"><span>Name</span><input v-model="form.name" list="rate-names" required maxlength="100" autocomplete="off"></label>
      <label class="field"><span>Quality grade</span><input v-model="form.quality_grade" list="rate-grades" maxlength="50" autocomplete="off"><small>Leave empty if there is only one quality.</small></label>
      <div class="pair">
        <MoneyField v-model="form.amount" label="Rate payable" />
        <label class="field"><span>Per</span><select v-model="form.rate_unit"><option v-for="u in units" :key="u">{{ u }}</option></select></label>
      </div>
      <datalist id="rate-stages"><option v-for="v in used('stage')" :key="v" :value="v" /></datalist>
      <datalist id="rate-names"><option v-for="v in used('name')" :key="v" :value="v" /></datalist>
      <datalist id="rate-grades"><option v-for="v in used('quality_grade')" :key="v" :value="v" /></datalist>
      <p v-if="old" class="soft">A new rate applies to work logged from now on.</p>
      <p v-if="problem" class="problem" role="alert">{{ problem }}</p>
      <div class="actions">
        <button class="btn main" :disabled="saving">Save rate</button>
        <button v-if="old" type="button" class="btn danger" :disabled="saving" @click="removeRate">Delete rate</button>
      </div>
    </form>
  </SidePanel>
</template>
