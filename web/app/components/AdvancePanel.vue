<script setup lang="ts">
import type { Advance, Labor } from '~/types/erp'

const props = defineProps<{ labor: Labor }>()
const emit = defineEmits<{ saved: [], close: [] }>()
const { notify } = useNotice()
const { confirm } = useConfirm()
const { saving, problem, save } = useSave()

const { data: advances, error, refresh } = useAsyncData(`advances-${props.labor.id}`, () => api<Advance[]>(`/advances?labor_id=${props.labor.id}`))
const form = reactive({ amount: '', given_on: today(), note: '' })

function submit() {
  return save(async () => {
    const amount = toPaise(form.amount)
    if (!amount) throw new Error('Enter the advance as an amount above 0, like 2000.')
    await api('/advances', 'POST', { labor_id: props.labor.id, amount_paise: amount, given_on: form.given_on, note: form.note })
    notify(`Advance of ${inr(amount)} saved`)
    Object.assign(form, { amount: '', note: '' })
    emit('saved')
    await refresh()
  })
}

async function removeAdvance(a: Advance) {
  if (!await confirm('Delete this advance?', `${inr(a.amount_paise)} given on ${longDate(a.given_on)}. This can't be undone.`, 'Delete advance')) return
  await save(async () => {
    await api(`/advances/${a.id}`, 'DELETE')
    notify('Advance deleted')
    emit('saved')
    await refresh()
  })
}
</script>

<template>
  <SidePanel :title="`Advance for ${labor.name}`" :note="`${inr(labor.advance_paise)} still to be cut from wages`" @close="emit('close')">
    <form class="form" @submit.prevent="submit">
      <div class="pair">
        <MoneyField v-model="form.amount" label="Amount" />
        <label class="field"><span>Given on</span><input v-model="form.given_on" type="date" :max="today()" required></label>
      </div>
      <label class="field"><span>Note</span><input v-model="form.note" maxlength="255" autocomplete="off"></label>
      <p v-if="problem" class="problem" role="alert">{{ problem }}</p>
      <div class="actions"><button class="btn main" :disabled="saving">Save advance</button></div>
    </form>

    <section class="section">
      <h2>Given so far</h2>
      <LoadState :error="error" :loading="!advances" @retry="refresh()">
        <p v-if="!advances?.length" class="soft">No advances yet.</p>
        <ul v-else>
          <li v-for="a in advances" :key="a.id">
            <div><strong>{{ inr(a.amount_paise) }}</strong> on {{ shortDate(a.given_on) }}<span v-if="a.note" class="soft">{{ a.note }}</span></div>
            <button type="button" class="btn small" :aria-label="`Delete advance of ${inr(a.amount_paise)}`" :disabled="saving" @click="removeAdvance(a)">Delete</button>
          </li>
        </ul>
      </LoadState>
    </section>
  </SidePanel>
</template>

<style scoped>
ul { list-style: none; margin: .5rem 0 0; padding: 0; }
li { display: flex; justify-content: space-between; align-items: center; gap: 1rem; padding: .6rem 0; border-bottom: 1px solid var(--rule-soft); }
li .soft { display: block; }
strong { font-weight: 640; }
</style>
