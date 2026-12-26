<script setup lang="ts">
import type { Labor, PieceRate, WorkEntry, WorkStatus } from '~/types/erp'

useHead({ title: 'Work' })
const { notify } = useNotice()

const month = ref(today().slice(0, 7))
const monthName = computed(() => new Date(`${month.value}-01T00:00`).toLocaleDateString('en-IN', { month: 'long', year: 'numeric' }))
const lastDay = computed(() => {
  const [y, m] = month.value.split('-').map(Number)
  return isoDate(new Date(y!, m!, 0))
})
function moveMonth(by: number) {
  const [y, m] = month.value.split('-').map(Number)
  month.value = isoDate(new Date(y!, m! - 1 + by, 1)).slice(0, 7)
  clearFilters()
}

const { data, error, refresh } = useAsyncData('work', async () => {
  const [entries, labors, rates] = await Promise.all([
    api<WorkEntry[]>(`/work-entries?from=${month.value}-01&to=${lastDay.value}`),
    api<Labor[]>('/labors'),
    api<PieceRate[]>('/piece-rates'),
  ])
  return { entries, labors, rates }
}, { watch: [month] })

// The cards and the list both follow these
const filters = reactive({ labor: '', date: '', stage: '', status: '', payment: '' })
const showAll = ref(false)
function clearFilters() {
  Object.assign(filters, { labor: '', date: '', stage: '', status: '', payment: '' })
  showAll.value = false
}
const filtered = computed(() => Object.values(filters).some(Boolean))
const stages = computed(() => [...new Set(data.value?.entries.map(e => e.stage))].sort())
const matching = computed(() => (data.value?.entries ?? []).filter(e =>
  (!filters.labor || e.labor_id === filters.labor)
  && (!filters.date || e.work_date === filters.date)
  && (!filters.stage || e.stage === filters.stage)
  && (!filters.status || e.work_status === filters.status)
  && (!filters.payment || e.payment_status === filters.payment)))
const shown = computed(() => (showAll.value ? matching.value : matching.value.slice(0, 20)))

const panel = ref<{ entry?: WorkEntry, laborId?: string, date?: string } | null>(null)

async function setStatus(entry: WorkEntry, event: Event) {
  const select = event.target as HTMLSelectElement
  try {
    await api(`/work-entries/${entry.id}/status`, 'PATCH', { work_status: select.value as WorkStatus })
    notify('Status saved')
  }
  catch (err) {
    select.value = entry.work_status
    notify(errorText(err), true)
  }
  await refresh()
}
</script>

<template>
  <div>
    <div class="page-head">
      <div>
        <h1>{{ monthName }}</h1>
        <p>{{ filtered ? 'Totals for the work that matches your filters.' : 'Totals for all work logged in this month.' }}</p>
      </div>
      <div class="actions">
        <button type="button" class="btn" @click="moveMonth(-1)">Previous month</button>
        <button type="button" class="btn" :disabled="month >= today().slice(0, 7)" @click="moveMonth(1)">Next month</button>
        <button v-if="data?.labors.length" type="button" class="btn main" @click="panel = {}">Log work</button>
      </div>
    </div>

    <LoadState :error="error" :loading="!data" @retry="refresh()">
      <div v-if="data && !data.labors.length" class="empty">
        <h2>Add your first labor</h2>
        <p>Add their name and daily rate on the Labor page, then log work here.</p>
        <NuxtLink to="/labors" class="btn main">Go to Labor</NuxtLink>
      </div>
      <template v-else-if="data">
        <WorkSummary :entries="matching" />

        <section class="section">
          <div class="section-head">
            <h2>Work in {{ monthName }}</h2>
            <button v-if="filtered" type="button" class="btn small" @click="clearFilters">Clear filters</button>
          </div>
          <div class="filters">
            <label class="field"><span>Labor</span>
              <select v-model="filters.labor"><option value="">All</option><option v-for="l in data.labors" :key="l.id" :value="l.id">{{ l.name }}</option></select>
            </label>
            <label class="field"><span>Date</span>
              <input v-model="filters.date" type="date" :min="`${month}-01`" :max="lastDay">
            </label>
            <label class="field"><span>Stage</span>
              <select v-model="filters.stage"><option value="">All</option><option v-for="s in stages" :key="s">{{ s }}</option></select>
            </label>
            <label class="field"><span>Work status</span>
              <select v-model="filters.status"><option value="">All</option><option v-for="(label, value) in statusLabels" :key="value" :value="value">{{ label }}</option></select>
            </label>
            <label class="field"><span>Payment</span>
              <select v-model="filters.payment"><option value="">All</option><option value="unpaid">Unpaid</option><option value="paid">Paid</option></select>
            </label>
          </div>

          <div v-if="!matching.length" class="empty">
            <p>{{ filtered ? 'No work matches these filters.' : `Nothing is logged in ${monthName} yet.` }}</p>
            <button v-if="filters.labor && filters.date" type="button" class="btn" @click="panel = { laborId: filters.labor, date: filters.date }">Log work for this date</button>
          </div>
          <div v-else class="sheet">
            <table class="table stack">
              <thead>
                <tr>
                  <th scope="col">Labor</th><th scope="col">Date</th><th scope="col">Time</th><th scope="col">Stage</th><th scope="col">Work</th>
                  <th scope="col" class="num">Amount</th><th scope="col">Work status</th><th scope="col">Payment</th><th scope="col"><span class="hidden">Edit</span></th>
                </tr>
              </thead>
              <tbody>
                <tr v-for="e in shown" :key="e.id">
                  <th scope="row">{{ e.labor_name }}</th>
                  <td data-label="Date" class="nowrap">{{ shortDate(e.work_date) }}</td>
                  <td data-label="Time" class="nowrap"><template v-if="e.time_in || e.time_out">{{ e.time_in ?? 'Not set' }} to {{ e.time_out ?? 'not set' }}</template></td>
                  <td data-label="Stage">{{ e.stage }}</td>
                  <td data-label="Work">{{ workLabel(e) }}</td>
                  <td data-label="Amount" class="num strong">{{ inr(e.amount_paise) }}</td>
                  <td data-label="Work status">
                    <span v-if="e.payment_status === 'paid'">{{ statusLabels[e.work_status] }}</span>
                    <select v-else class="status" :value="e.work_status" :aria-label="`Work status for ${e.labor_name}, ${shortDate(e.work_date)}`" @change="setStatus(e, $event)">
                      <option v-for="(label, value) in statusLabels" :key="value" :value="value">{{ label }}</option>
                    </select>
                  </td>
                  <td data-label="Payment">
                    <span v-if="e.payment_status === 'paid'" class="tag paid">Paid</span>
                    <span v-else class="tag" :class="e.work_status === 'done' ? 'due' : 'open'">Unpaid</span>
                  </td>
                  <td class="row-actions">
                    <div class="actions">
                      <NuxtLink v-if="e.wage_payout_id" :to="`/payouts/${e.wage_payout_id}`" class="btn small">See payout</NuxtLink>
                      <button v-else type="button" class="btn small" @click="panel = { entry: e }">Edit</button>
                    </div>
                  </td>
                </tr>
              </tbody>
            </table>
          </div>
          <button v-if="matching.length > shown.length" type="button" class="btn more" @click="showAll = true">Show all {{ matching.length }}</button>
        </section>
      </template>
    </LoadState>

    <WorkForm
      v-if="panel && data" :labors="data.labors" :rates="data.rates" :entries="data.entries" v-bind="panel"
      @saved="refresh()" @close="panel = null"
    />
  </div>
</template>

<style scoped>
.filters { display: grid; grid-template-columns: repeat(auto-fit, minmax(9rem, 1fr)); gap: .75rem; margin-bottom: 1rem; max-width: 60rem; }
.status { min-height: 2.25rem; min-width: 8.2rem; padding: .1rem .5rem; }
.nowrap { white-space: nowrap; }
.more { margin-top: .9rem; }
.hidden { position: absolute; clip-path: inset(50%); width: 1px; height: 1px; overflow: hidden; }
@media (max-width: 760px) {
  .filters { grid-template-columns: 1fr 1fr; }
  .status { width: auto; }
  .page-head .main { order: -1; width: 100%; }
}
</style>
