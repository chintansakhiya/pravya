<script setup lang="ts">
import type { Labor, PieceRate, WorkEntry } from '~/types/erp'

const props = defineProps<{
  labors: Labor[]
  rates: PieceRate[]
  entries: WorkEntry[]
  entry?: WorkEntry
  laborId?: string
  date?: string
}>()
const emit = defineEmits<{ saved: [], close: [] }>()
const { notify } = useNotice()
const { confirm } = useConfirm()
const { saving, problem, save } = useSave()

const old = props.entry
const form = reactive({
  labor_id: old?.labor_id ?? props.laborId ?? '',
  work_date: old?.work_date ?? props.date ?? today(),
  pay_type: old?.pay_type ?? 'daily',
  days: old?.days ?? 1,
  stage: old?.pay_type === 'daily' ? old.stage : '',
  piece_rate_id: old?.piece_rate_id ?? '',
  quantity: old?.quantity ? String(old.quantity) : '',
  time_in: old?.time_in ?? '',
  time_out: old?.time_out ?? '',
  work_status: old?.work_status ?? 'done',
})

const labor = computed(() => props.labors.find(l => l.id === form.labor_id))
const rate = computed(() => props.rates.find(r => r.id === form.piece_rate_id))
const stages = computed(() => [...new Set([...props.rates.map(r => r.stage), ...props.entries.map(e => e.stage)])].sort())

// A rate that has been deleted since is still used when its old work is edited
const deletedRate = computed(() => (old?.pay_type === 'piece' && !old.piece_rate_id ? old : null))

// Another half day may already be logged on this date
const alreadyLogged = computed(() => props.entries
  .filter(e => e.id !== old?.id && e.labor_id === form.labor_id && e.work_date === form.work_date)
  .reduce((sum, e) => sum + (e.days ?? 0), 0))

watch(() => form.labor_id, () => {
  if (labor.value && !old) form.pay_type = labor.value.daily_rate_paise ? 'daily' : 'piece'
}, { immediate: true })
watch(alreadyLogged, (days) => {
  if (days === 0.5) form.days = 0.5
}, { immediate: true })

const ratePaise = computed(() => {
  if (form.pay_type === 'daily') {
    return old?.pay_type === 'daily' && old.labor_id === form.labor_id ? old.rate_paise : (labor.value?.daily_rate_paise ?? 0)
  }
  return old?.pay_type === 'piece' && (old.piece_rate_id ?? '') === form.piece_rate_id ? old.rate_paise : (rate.value?.rate_payable_paise ?? 0)
})
const unit = computed(() => rate.value?.rate_unit ?? deletedRate.value?.rate_unit ?? '')
const earns = computed(() => {
  const amount = form.pay_type === 'daily' ? form.days : Number(form.quantity)
  return ratePaise.value && amount > 0 ? Math.round(ratePaise.value * amount) : null
})

function submit(another: boolean) {
  return save(async () => {
    if (!form.labor_id) throw new Error('Choose a labor.')
    if (form.pay_type === 'piece' && !form.piece_rate_id && !deletedRate.value) throw new Error('Choose the piece work.')
    if (form.pay_type === 'piece' && !(Number(form.quantity) > 0)) throw new Error('Enter how much was made, as a number above 0.')

    const body = { ...form, quantity: form.pay_type === 'piece' ? Number(form.quantity) : 0 }
    await api(old ? `/work-entries/${old.id}` : '/work-entries', old ? 'PUT' : 'POST', body)
    notify('Work saved')
    emit('saved')
    if (another) Object.assign(form, { labor_id: '', quantity: '', days: 1 })
    else emit('close')
  })
}

async function removeEntry() {
  if (!old) return
  if (!await confirm('Delete this work?', `${old.labor_name}, ${shortDate(old.work_date)}: ${workLabel(old)}. This can't be undone.`, 'Delete work')) return
  await save(async () => {
    await api(`/work-entries/${old.id}`, 'DELETE')
    notify('Work deleted')
    emit('saved')
    emit('close')
  })
}
</script>

<template>
  <SidePanel :title="old ? 'Edit work' : 'Log work'" @close="emit('close')">
    <form class="form" @submit.prevent="submit(false)">
      <div class="pair">
        <label class="field">
          <span>Labor</span>
          <select v-model="form.labor_id" required>
            <option value="" disabled>Choose</option>
            <option v-for="l in labors" :key="l.id" :value="l.id">{{ l.name }}</option>
          </select>
        </label>
        <label class="field">
          <span>Date</span>
          <input v-model="form.work_date" type="date" :max="today()" required>
        </label>
      </div>

      <fieldset class="choice">
        <legend>Paid by</legend>
        <div>
          <label><input v-model="form.pay_type" type="radio" name="pay_type" value="daily"><span>Day</span></label>
          <label><input v-model="form.pay_type" type="radio" name="pay_type" value="piece"><span>Piece</span></label>
        </div>
      </fieldset>

      <template v-if="form.pay_type === 'daily'">
        <fieldset class="choice">
          <legend>Time worked</legend>
          <div>
            <label><input v-model="form.days" type="radio" name="days" :value="1" :disabled="alreadyLogged > 0"><span>Full day</span></label>
            <label><input v-model="form.days" type="radio" name="days" :value="0.5" :disabled="alreadyLogged >= 1"><span>Half day</span></label>
          </div>
          <small v-if="alreadyLogged === 0.5">A half day is already logged on this date.</small>
          <small v-else-if="alreadyLogged >= 1">A full day is already logged on this date.</small>
        </fieldset>
        <label class="field">
          <span>Stage</span>
          <input v-model="form.stage" list="stages" required maxlength="100" autocomplete="off">
          <datalist id="stages"><option v-for="s in stages" :key="s" :value="s" /></datalist>
        </label>
        <p v-if="labor && !ratePaise" class="problem">{{ labor.name }} has no daily rate. Set it on the Labor page, or choose Piece.</p>
      </template>

      <template v-else>
        <label class="field">
          <span>Piece work</span>
          <select v-model="form.piece_rate_id" :required="!deletedRate">
            <option v-if="deletedRate" value="">{{ pieceLabel({ name: deletedRate.piece_name, grade: deletedRate.quality_grade }) }} (old rate)</option>
            <option v-else value="" disabled>Choose</option>
            <optgroup v-for="s in new Set(rates.map(r => r.stage))" :key="s" :label="s">
              <option v-for="r in rates.filter(x => x.stage === s)" :key="r.id" :value="r.id">
                {{ pieceLabel({ name: r.name, grade: r.quality_grade }) }} at {{ inr(r.rate_payable_paise) }} per {{ r.rate_unit }}
              </option>
            </optgroup>
          </select>
          <small v-if="!rates.length">No piece rates yet. Add them on the Rates page.</small>
        </label>
        <label class="field">
          <span>Quantity{{ unit ? ` (${unit})` : '' }}</span>
          <input v-model="form.quantity" inputmode="decimal" required autocomplete="off">
        </label>
      </template>

      <div class="pair">
        <label class="field"><span>Time in</span><input v-model="form.time_in" type="time"></label>
        <label class="field"><span>Time out</span><input v-model="form.time_out" type="time"></label>
      </div>

      <fieldset class="choice">
        <legend>Work status</legend>
        <div>
          <label v-for="(label, value) in statusLabels" :key="value">
            <input v-model="form.work_status" type="radio" name="work_status" :value="value"><span>{{ label }}</span>
          </label>
        </div>
        <small>Only work marked Done can be paid.</small>
      </fieldset>

      <dl class="sum">
        <div class="total"><dt>Earns</dt><dd>{{ earns === null ? '₹0' : inr(earns) }}</dd></div>
      </dl>
      <p v-if="problem" class="problem" role="alert">{{ problem }}</p>
      <div class="actions">
        <button class="btn main" :disabled="saving">Save work</button>
        <button v-if="!old" type="button" class="btn" :disabled="saving" @click="submit(true)">Save and log another</button>
        <button v-else type="button" class="btn danger" :disabled="saving" @click="removeEntry">Delete work</button>
      </div>
    </form>
  </SidePanel>
</template>
