<script setup lang="ts">
import type { Advance, WagePayout, WagePayoutDetail, WorkEntry } from '~/types/erp'

const id = String(useRoute().params.id)
const { notify } = useNotice()
const { confirm } = useConfirm()

const { data, error, refresh } = useAsyncData(`payout-${id}`, async () => {
  const slip = await api<WagePayoutDetail>(`/wage-payouts/${id}`)
  const [advances, payouts] = await Promise.all([
    api<Advance[]>(`/advances?labor_id=${slip.labor_id}`),
    api<WagePayout[]>(`/wage-payouts?labor_id=${slip.labor_id}`),
  ])
  // The balance as it stood right after this payment, so an old slip never changes
  const before = <T extends { created_at: string }>(rows: T[]) => rows.filter(r => r.created_at <= slip.created_at)
  const given = before(advances).reduce((sum, a) => sum + a.amount_paise, 0)
  const cut = before(payouts).reduce((sum, p) => sum + p.advance_deducted_paise, 0)
  return { slip, advanceLeft: given - cut }
})
const slip = computed(() => data.value?.slip)

// Also the file name when the slip is saved as a PDF
useHead({ title: () => (slip.value ? `Wage slip, ${slip.value.labor_name}, ${longDate(slip.value.paid_on)}` : 'Wage slip') })

interface WorkLine { key: string, work: string, stage: string, amount: string, rate: string, paise: number }

// The same work on many days becomes one line, such as "20 days at ₹550"
const lines = computed<WorkLine[]>(() => {
  const groups = new Map<string, WorkEntry[]>()
  for (const e of slip.value?.entries ?? []) {
    const key = [e.pay_type, e.stage, e.piece_name, e.quality_grade, e.rate_unit, e.rate_paise].join('|')
    groups.set(key, [...(groups.get(key) ?? []), e])
  }
  return [...groups].map(([key, entries]) => {
    const first = entries[0]!
    const daily = first.pay_type === 'daily'
    const total = entries.reduce((sum, e) => sum + ((daily ? e.days : e.quantity) ?? 0), 0)
    return {
      key,
      work: daily ? 'Day work' : pieceLabel({ name: first.piece_name, grade: first.quality_grade }),
      stage: first.stage,
      amount: daily ? days(total) : quantityLabel(Number(total.toFixed(3)), first.rate_unit),
      rate: `${inr(first.rate_paise)} per ${daily ? 'day' : first.rate_unit}`,
      paise: entries.reduce((sum, e) => sum + e.amount_paise, 0),
    }
  })
})

const days = (n: number) => `${dayCount(n)} ${n > 1 ? 'days' : 'day'}`
const print = () => window.print()

async function undo() {
  if (!slip.value) return
  const yes = await confirm(
    'Undo this payout?',
    `The work of ${slip.value.labor_name} goes back to unpaid, and any advance that was cut returns to the balance. The wage slip is deleted.`,
    'Undo payout',
  )
  if (!yes) return
  try {
    await api(`/wage-payouts/${id}`, 'DELETE')
    notify('Payout undone')
    await navigateTo('/payouts')
  }
  catch (err) {
    notify(errorText(err), true)
  }
}
</script>

<template>
  <div class="slip-page">
    <div class="bar no-print">
      <NuxtLink to="/payouts">Back to payouts</NuxtLink>
      <button v-if="slip" type="button" class="btn main" @click="print">Print or save as PDF</button>
    </div>

    <LoadState :error="error" :loading="!data" @retry="refresh()">
      <template v-if="data && slip">
        <article class="slip">
          <header>
            <p class="brand">Pravya</p>
            <p>Wage slip</p>
          </header>

          <h1>{{ slip.labor_name }}</h1>
          <dl class="facts">
            <div><dt>Work dates</dt><dd>{{ period(slip.period_from, slip.period_to) }}</dd></div>
            <div><dt>Paid on</dt><dd>{{ longDate(slip.paid_on) }}</dd></div>
          </dl>

          <section>
            <h2>Work done</h2>
            <table class="table stack">
              <thead>
                <tr><th scope="col">Work</th><th scope="col">Stage</th><th scope="col" class="num">Total</th><th scope="col" class="num">Rate</th><th scope="col" class="num">Amount</th></tr>
              </thead>
              <tbody>
                <tr v-for="l in lines" :key="l.key">
                  <th scope="row">{{ l.work }}</th>
                  <td data-label="Stage">{{ l.stage }}</td>
                  <td data-label="Total" class="num">{{ l.amount }}</td>
                  <td data-label="Rate" class="num">{{ l.rate }}</td>
                  <td data-label="Amount" class="num strong">{{ inr(l.paise) }}</td>
                </tr>
              </tbody>
            </table>
          </section>

          <dl class="sum">
            <template v-if="slip.daily_pay_paise && slip.piece_pay_paise">
              <div><dt>Daily pay, {{ days(slip.total_days) }}</dt><dd>{{ inr(slip.daily_pay_paise) }}</dd></div>
              <div><dt>Piece pay</dt><dd>{{ inr(slip.piece_pay_paise) }}</dd></div>
            </template>
            <div><dt>Gross pay</dt><dd>{{ inr(slip.gross_paise) }}</dd></div>
            <div v-if="slip.advance_deducted_paise"><dt>Advance cut</dt><dd>{{ inr(-slip.advance_deducted_paise) }}</dd></div>
            <div class="total"><dt>Amount paid</dt><dd>{{ inr(slip.net_paise) }}</dd></div>
            <div v-if="data.advanceLeft > 0 || slip.advance_deducted_paise" class="soft"><dt>Advance left after this payment</dt><dd>{{ inr(data.advanceLeft) }}</dd></div>
          </dl>

          <div class="signs">
            <p>Signature of labor</p>
            <p>Signature of manager</p>
          </div>
        </article>

        <div class="undo no-print">
          <p>Paid by mistake? Undoing makes this work unpaid again.</p>
          <button type="button" class="btn danger small" @click="undo">Undo payout</button>
        </div>
      </template>
    </LoadState>
  </div>
</template>

<style scoped>
.slip-page { max-width: 50rem; }
.bar { display: flex; flex-wrap: wrap; align-items: center; justify-content: space-between; gap: .75rem; margin-bottom: 1rem; }

.slip { background: var(--sheet); border: 1px solid var(--rule); border-top: 6px solid var(--cloth); padding: 1.5rem clamp(1rem, 4vw, 2.5rem) 2.25rem; }
header { display: flex; justify-content: space-between; align-items: baseline; gap: 1rem; margin-bottom: 1.25rem; color: var(--ink-soft); }
.brand { color: var(--cloth); font-size: 1.3rem; font-weight: 700; font-stretch: 120%; }

.facts { margin: .9rem 0 2rem; display: grid; gap: .25rem; }
.facts div { display: flex; gap: .75rem; }
.facts dt { color: var(--ink-soft); min-width: 5.6rem; }
.facts dd { margin: 0; }
section h2 { margin-bottom: .4rem; }
.table th, .table td { padding-inline: .5rem; }
.table th:first-child { padding-left: 0; }
.table th:last-child, .table td:last-child { padding-right: 0; }
.sum { margin: 0 0 0 auto; max-width: 24rem; padding-top: .9rem; }
.sum .total { border-top: 1px solid var(--rule); padding-top: .4rem; margin-top: .2rem; }

.signs { display: flex; justify-content: space-between; gap: 2rem; margin-top: 4.5rem; }
.signs p { flex: 0 1 15rem; border-top: 1px solid var(--ink); padding-top: .35rem; }
.undo { display: flex; flex-wrap: wrap; align-items: center; justify-content: space-between; gap: .75rem; margin-top: 1.25rem; color: var(--ink-soft); }

@media screen and (max-width: 760px) {
  .table.stack tr, .table.stack th, .table.stack td { padding-inline: 0; }
  .bar .btn { width: 100%; order: -1; }
  .signs { gap: 1.25rem; }
}
</style>

<style>
/* The page is laid out for a phone or a screen, so paper gets its own rules */
@media print {
  @page { size: A4; margin: 14mm; }
  .slip-page { max-width: none; }
  .slip-page .slip { border-width: 6px 0 0; padding: 1.25rem 0 0; font-size: 11pt; -webkit-print-color-adjust: exact; print-color-adjust: exact; }
  .slip-page .sum, .slip-page .signs, .slip-page tr { break-inside: avoid; }
}
</style>
