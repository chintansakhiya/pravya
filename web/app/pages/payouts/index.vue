<script setup lang="ts">
import type { PayoutPreview, WagePayout } from '~/types/erp'

useHead({ title: 'Payouts' })
const upto = ref(today())
const { data, error, refresh } = useAsyncData('payouts', async () => {
  const [due, past] = await Promise.all([
    api<PayoutPreview[]>(`/wage-payouts/preview?upto=${upto.value}`),
    api<WagePayout[]>('/wage-payouts'),
  ])
  return { due, past }
}, { watch: [upto] })

const total = (rows: PayoutPreview[], key: 'daily_pay_paise' | 'piece_pay_paise' | 'gross_paise') => rows.reduce((sum, r) => sum + r[key], 0)
const paying = ref<PayoutPreview | null>(null)
</script>

<template>
  <div>
    <div class="page-head">
      <div>
        <h1>Payouts</h1>
        <p>Finished work that has not been paid yet, added up for each labor.</p>
      </div>
      <label class="field"><span>Pay work up to</span><input v-model="upto" type="date" :max="today()" required></label>
    </div>

    <LoadState :error="error" :loading="!data" @retry="refresh()">
      <template v-if="data">
        <div v-if="!data.due.length" class="empty">
          <h2>Everyone is paid</h2>
          <p>There is no finished, unpaid work up to {{ longDate(upto) }}. Work shows up here once its status is Done.</p>
        </div>
        <div v-else class="sheet">
          <table class="table stack">
            <thead>
              <tr>
                <th scope="col">Labor</th><th scope="col">Work dates</th><th scope="col" class="num">Total days</th><th scope="col" class="num">Daily rate</th><th scope="col" class="num">Daily pay</th>
                <th scope="col" class="num">Piece pay</th><th scope="col" class="num">Gross</th><th scope="col" class="num">Advance</th><th scope="col" />
              </tr>
            </thead>
            <tbody>
              <tr v-for="r in data.due" :key="r.labor_id">
                <th scope="row">{{ r.labor_name }}</th>
                <td data-label="Work dates">{{ period(r.period_from, r.period_to) }}</td>
                <td data-label="Total days" class="num">{{ dayCount(r.total_days) }}</td>
                <td data-label="Daily rate" class="num">{{ r.daily_rate_paise ? inr(r.daily_rate_paise) : 'Piece work' }}</td>
                <td data-label="Daily pay" class="num">{{ inr(r.daily_pay_paise) }}</td>
                <td data-label="Piece pay" class="num">{{ inr(r.piece_pay_paise) }}</td>
                <td data-label="Gross" class="num strong">{{ inr(r.gross_paise) }}</td>
                <td data-label="Advance" class="num">{{ inr(r.advance_paise) }}</td>
                <td class="row-actions"><div class="actions"><button type="button" class="btn main small" @click="paying = r">Pay</button></div></td>
              </tr>
            </tbody>
            <tfoot>
              <tr>
                <th scope="row" colspan="4">Total for {{ data.due.length }} {{ data.due.length === 1 ? 'labor' : 'labors' }}</th>
                <td data-label="Daily pay" class="num">{{ inr(total(data.due, 'daily_pay_paise')) }}</td>
                <td data-label="Piece pay" class="num">{{ inr(total(data.due, 'piece_pay_paise')) }}</td>
                <td data-label="Gross" class="num">{{ inr(total(data.due, 'gross_paise')) }}</td>
                <td colspan="2" />
              </tr>
            </tfoot>
          </table>
        </div>

        <section class="section">
          <div class="section-head"><h2>Paid so far</h2></div>
          <div v-if="!data.past.length" class="empty"><p>Payments you record will be listed here, each with a wage slip you can print.</p></div>
          <div v-else class="sheet">
            <table class="table stack">
              <thead>
                <tr>
                  <th scope="col">Labor</th><th scope="col">Paid on</th><th scope="col">Work dates</th><th scope="col" class="num">Total days</th>
                  <th scope="col" class="num">Gross</th><th scope="col" class="num">Advance cut</th><th scope="col" class="num">Paid</th><th scope="col" />
                </tr>
              </thead>
              <tbody>
                <tr v-for="p in data.past" :key="p.id">
                  <th scope="row">{{ p.labor_name }}</th>
                  <td data-label="Paid on">{{ shortDate(p.paid_on) }}</td>
                  <td data-label="Work dates">{{ period(p.period_from, p.period_to) }}</td>
                  <td data-label="Total days" class="num">{{ dayCount(p.total_days) }}</td>
                  <td data-label="Gross" class="num">{{ inr(p.gross_paise) }}</td>
                  <td data-label="Advance cut" class="num">{{ inr(p.advance_deducted_paise) }}</td>
                  <td data-label="Paid" class="num strong">{{ inr(p.net_paise) }}</td>
                  <td class="row-actions"><div class="actions"><NuxtLink :to="`/payouts/${p.id}`" class="btn small">Wage slip</NuxtLink></div></td>
                </tr>
              </tbody>
            </table>
          </div>
        </section>
      </template>
    </LoadState>

    <PayForm v-if="paying" :due="paying" :upto="upto" @saved="refresh()" @close="paying = null" />
  </div>
</template>
