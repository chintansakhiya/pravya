<script setup lang="ts">
import type { KycStatus } from '~/types/erp'

useHead({ title: 'KYC' })
const { data: rows, error, refresh } = useAsyncData('kycs', () => api<KycStatus[]>('/kycs'))
const editing = ref<KycStatus | null>(null)
const missing = computed(() => rows.value?.filter(r => !r.aadhaar_name || !r.has_file).length ?? 0)
</script>

<template>
  <div>
    <div class="page-head">
      <div>
        <h1>KYC</h1>
        <p v-if="rows?.length">{{ missing ? `${missing} of ${rows.length} still need Aadhaar details or a card.` : 'Every labor has Aadhaar details and a card.' }}</p>
      </div>
    </div>

    <LoadState :error="error" :loading="!rows" @retry="refresh()">
      <div v-if="!rows?.length" class="empty">
        <h2>No labor yet</h2>
        <p>Add labor first. Their Aadhaar details can then be saved here.</p>
        <NuxtLink to="/labors" class="btn main">Go to Labor</NuxtLink>
      </div>
      <div v-else class="sheet">
        <table class="table stack">
          <thead>
            <tr><th scope="col">Labor</th><th scope="col">Name on card</th><th scope="col">Aadhaar number</th><th scope="col">Card</th><th scope="col" /></tr>
          </thead>
          <tbody>
            <tr v-for="r in rows" :key="r.labor_id">
              <th scope="row">{{ r.labor_name }}</th>
              <td data-label="Name on card">{{ r.aadhaar_name }}</td>
              <td data-label="Aadhaar number">{{ r.aadhaar_last4 ? `Ends in ${r.aadhaar_last4}` : 'Not added' }}</td>
              <td data-label="Card">
                <a v-if="r.has_file" :href="`/api/v1/labors/${r.labor_id}/kyc/file`" target="_blank" rel="noopener">View card</a>
                <span v-else class="tag due">Missing</span>
              </td>
              <td class="row-actions"><div class="actions"><button type="button" class="btn small" :aria-label="`${r.aadhaar_name ? 'Edit' : 'Add'} KYC for ${r.labor_name}`" @click="editing = r">{{ r.aadhaar_name ? 'Edit' : 'Add KYC' }}</button></div></td>
            </tr>
          </tbody>
        </table>
      </div>
    </LoadState>

    <KycForm v-if="editing" :labor="editing" @saved="refresh()" @close="editing = null" />
  </div>
</template>
