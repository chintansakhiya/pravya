<script setup lang="ts">
import type { WorkEntry } from '~/types/erp'

const props = defineProps<{ entries: WorkEntry[] }>()

const totals = computed(() => {
  const t = { pay: 0, days: 0, piecePay: 0, paid: 0, paidCount: 0, due: 0, dueLabors: new Set<string>(), openCount: 0, openWorth: 0 }
  for (const e of props.entries) {
    if (e.work_status !== 'done') {
      t.openCount++
      t.openWorth += e.amount_paise
      continue
    }
    t.pay += e.amount_paise
    t.days += e.days ?? 0
    if (e.pay_type === 'piece') t.piecePay += e.amount_paise
    if (e.payment_status === 'paid') {
      t.paid += e.amount_paise
      t.paidCount++
    }
    else {
      t.due += e.amount_paise
      t.dueLabors.add(e.labor_id)
    }
  }
  return t
})

const count = (n: number, one: string, many: string) => `${n} ${n === 1 ? one : many}`
</script>

<template>
  <dl class="cards">
    <div>
      <dt>Total pay</dt>
      <dd>{{ inr(totals.pay) }}</dd>
      <dd class="note">{{ dayCount(totals.days) }} {{ totals.days > 1 || !totals.days ? 'days' : 'day' }}, {{ inr(totals.piecePay) }} from piece work</dd>
    </div>
    <div class="due">
      <dt>To be paid</dt>
      <dd>{{ inr(totals.due) }}</dd>
      <dd class="note">{{ totals.due ? `To ${count(totals.dueLabors.size, 'labor', 'labors')}` : 'Nothing is due' }}</dd>
    </div>
    <div class="paid">
      <dt>Paid</dt>
      <dd>{{ inr(totals.paid) }}</dd>
      <dd class="note">For {{ count(totals.paidCount, 'work entry', 'work entries') }}</dd>
    </div>
    <div class="open">
      <dt>Not finished</dt>
      <dd>{{ totals.openCount }}</dd>
      <dd class="note">Worth {{ inr(totals.openWorth) }} when done</dd>
    </div>
  </dl>
</template>

<style scoped>
.cards { display: grid; grid-template-columns: repeat(4, minmax(0, 1fr)); gap: 1rem; margin: 0; }
.cards > div { padding: 1.1rem 1.25rem; background: var(--sheet); border: 1px solid var(--rule); }
.cards .due { background: var(--turmeric-pale); border-color: #ecd28c; }
.cards .paid { background: var(--leaf-pale); border-color: #abd3bf; }
dt { font-weight: 540; }
dd { margin: .15rem 0 0; font-size: 1.85rem; line-height: 1.2; font-weight: 660; }
dd.note { margin-top: .35rem; font-size: 1rem; font-weight: 400; color: var(--ink-soft); }
@media (max-width: 1100px) { .cards { grid-template-columns: 1fr 1fr; } }
@media (max-width: 760px) {
  .cards { gap: .6rem; }
  .cards > div { padding: .8rem .85rem; }
  dd { font-size: 1.4rem; }
}
</style>
