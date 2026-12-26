<script setup lang="ts">
import type { PieceRate } from '~/types/erp'

useHead({ title: 'Piece rates' })
const { data: rates, error, refresh } = useAsyncData('rates', () => api<PieceRate[]>('/piece-rates'))
const editing = ref<PieceRate | 'new' | null>(null)
</script>

<template>
  <div>
    <div class="page-head">
      <div>
        <h1>Piece rates</h1>
        <p>What you pay for each piece of work, by stage and quality grade.</p>
      </div>
      <button type="button" class="btn main" @click="editing = 'new'">Add rate</button>
    </div>

    <LoadState :error="error" :loading="!rates" @retry="refresh()">
      <div v-if="!rates?.length" class="empty">
        <h2>No piece rates yet</h2>
        <p>Add a rate for each stage, such as stitching a collar at ₹8 per piece. You can then log piece work.</p>
      </div>
      <div v-else class="sheet">
        <table class="table stack">
          <thead>
            <tr><th scope="col">Name</th><th scope="col">Stage</th><th scope="col">Quality grade</th><th scope="col">Rate unit</th><th scope="col" class="num">Rate payable</th><th scope="col" /></tr>
          </thead>
          <tbody>
            <tr v-for="r in rates" :key="r.id">
              <th scope="row">{{ r.name }}</th>
              <td data-label="Stage">{{ r.stage }}</td>
              <td data-label="Quality grade">{{ r.quality_grade }}</td>
              <td data-label="Rate unit">Per {{ r.rate_unit }}</td>
              <td data-label="Rate payable" class="num strong">{{ inr(r.rate_payable_paise) }}</td>
              <td class="row-actions"><div class="actions"><button type="button" class="btn small" :aria-label="`Edit ${r.stage}, ${r.name}`" @click="editing = r">Edit</button></div></td>
            </tr>
          </tbody>
        </table>
      </div>
    </LoadState>

    <RateForm v-if="editing" :rates="rates ?? []" :rate="editing === 'new' ? undefined : editing" @saved="refresh()" @close="editing = null" />
  </div>
</template>
