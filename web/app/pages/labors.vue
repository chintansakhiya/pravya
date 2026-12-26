<script setup lang="ts">
import type { Labor } from '~/types/erp'

useHead({ title: 'Labor' })
const { data: labors, error, refresh } = useAsyncData('labors', () => api<Labor[]>('/labors'))
const sum = (key: 'unpaid_paise' | 'advance_paise' | 'total_paise') => (labors.value ?? []).reduce((t, l) => t + l[key], 0)

const editing = ref<Labor | 'new' | null>(null)
const advanceFor = ref<string | null>(null)
const advanceLabor = computed(() => labors.value?.find(l => l.id === advanceFor.value))
</script>

<template>
  <div>
    <div class="page-head">
      <div>
        <h1>Labor</h1>
        <p>Total is the unpaid salary minus the advance still to be cut.</p>
      </div>
      <button type="button" class="btn main" @click="editing = 'new'">Add labor</button>
    </div>

    <LoadState :error="error" :loading="!labors" @retry="refresh()">
      <div v-if="!labors?.length" class="empty">
        <h2>No labor yet</h2>
        <p>Add each person with their daily rate. You can then log their work and give advances.</p>
      </div>
      <div v-else class="sheet">
        <table class="table stack">
          <thead>
            <tr>
              <th scope="col">Name</th><th scope="col" class="num">Daily rate</th><th scope="col" class="num">Unpaid salary</th>
              <th scope="col" class="num">Advance</th><th scope="col" class="num">Total</th><th scope="col" />
            </tr>
          </thead>
          <tbody>
            <tr v-for="l in labors" :key="l.id">
              <th scope="row">{{ l.name }} <span v-if="l.phone" class="sub">{{ l.phone }}</span></th>
              <td data-label="Daily rate" class="num">{{ l.daily_rate_paise ? inr(l.daily_rate_paise) : 'Piece work' }}</td>
              <td data-label="Unpaid salary" class="num">{{ inr(l.unpaid_paise) }}</td>
              <td data-label="Advance" class="num">{{ inr(l.advance_paise) }}</td>
              <td data-label="Total" class="num strong">
                <template v-if="l.total_paise < 0">Owes {{ inr(-l.total_paise) }}</template>
                <template v-else>{{ inr(l.total_paise) }}</template>
              </td>
              <td class="row-actions">
                <div class="actions">
                  <button type="button" class="btn small" :aria-label="`Advance for ${l.name}`" @click="advanceFor = l.id">Advance</button>
                  <button type="button" class="btn small" :aria-label="`Edit ${l.name}`" @click="editing = l">Edit</button>
                </div>
              </td>
            </tr>
          </tbody>
          <tfoot>
            <tr>
              <th scope="row" colspan="2">All labor</th>
              <td data-label="Unpaid salary" class="num">{{ inr(sum('unpaid_paise')) }}</td>
              <td data-label="Advance" class="num">{{ inr(sum('advance_paise')) }}</td>
              <td data-label="Total" class="num">{{ inr(sum('total_paise')) }}</td>
              <td />
            </tr>
          </tfoot>
        </table>
      </div>
    </LoadState>

    <LaborForm v-if="editing" :labor="editing === 'new' ? undefined : editing" @saved="refresh()" @close="editing = null" />
    <AdvancePanel v-if="advanceLabor" :labor="advanceLabor" @saved="refresh()" @close="advanceFor = null" />
  </div>
</template>
