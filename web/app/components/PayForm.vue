<script setup lang="ts">
import type { PayoutPreview, WagePayoutDetail } from '~/types/erp'

const props = defineProps<{ due: PayoutPreview, upto: string }>()
const emit = defineEmits<{ saved: [], close: [] }>()
const { notify } = useNotice()
const { saving, problem, save } = useSave()

// Starts at 0, so wages are never cut without the manager choosing to
const cut = ref('0')
const cutPaise = computed(() => (cut.value.trim() ? toPaise(cut.value) : 0))
const cutProblem = computed(() => {
  if (cutPaise.value === null) return 'Enter the advance cut as an amount, like 500 or 500.50.'
  if (cutPaise.value > props.due.max_advance_deduction_paise) return `You can cut at most ${inr(props.due.max_advance_deduction_paise)} from this payout.`
  return ''
})
const net = computed(() => props.due.gross_paise - (cutPaise.value ?? 0))

function pay() {
  return save(async () => {
    if (cutProblem.value) throw new Error(cutProblem.value)
    const payout = await api<WagePayoutDetail>('/wage-payouts', 'POST', {
      labor_id: props.due.labor_id, upto: props.upto, advance_deducted_paise: cutPaise.value,
    })
    notify(`Paid ${inr(payout.net_paise)} to ${payout.labor_name}`)
    emit('saved')
    emit('close')
  })
}
</script>

<template>
  <SidePanel :title="`Pay ${due.labor_name}`" :note="`Work from ${period(due.period_from, due.period_to)}`" @close="emit('close')">
    <form class="form" @submit.prevent="pay">
      <dl class="sum">
        <div><dt>Daily pay, {{ dayCount(due.total_days) }} days</dt><dd>{{ inr(due.daily_pay_paise) }}</dd></div>
        <div><dt>Piece pay</dt><dd>{{ inr(due.piece_pay_paise) }}</dd></div>
        <div class="gross"><dt>Gross</dt><dd>{{ inr(due.gross_paise) }}</dd></div>
      </dl>
      <div v-if="due.max_advance_deduction_paise > 0" class="cut">
        <MoneyField v-model="cut" label="Cut from advance" :hint="`${due.labor_name} has an advance of ${inr(due.advance_paise)} still to be cut.`" />
        <button type="button" class="btn small" @click="cut = paiseText(due.max_advance_deduction_paise)">Cut {{ inr(due.max_advance_deduction_paise) }}</button>
      </div>
      <dl class="sum">
        <div class="total"><dt>To pay</dt><dd>{{ cutProblem ? '' : inr(net) }}</dd></div>
      </dl>
      <p v-if="problem || cutProblem" class="problem" role="alert">{{ problem || cutProblem }}</p>
      <div class="actions">
        <button class="btn main" :disabled="saving || !!cutProblem">{{ cutProblem ? 'Record payment' : `Record payment of ${inr(net)}` }}</button>
      </div>
      <p class="soft">This only records the payment. Hand over or transfer the money yourself.</p>
    </form>
  </SidePanel>
</template>

<style scoped>
.gross { font-weight: 640; }
.cut { display: grid; gap: .6rem; justify-items: start; }
.cut > .field { width: 100%; }
</style>
