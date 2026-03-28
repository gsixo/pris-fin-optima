<template>
  <div class="modal-backdrop" @click.self="emit('close')">
    <div class="modal">
      <h2>Bulk Import (JSON)</h2>
      <p class="hint">Paste a JSON array of transactions:</p>
      <pre class="example">
[
  {
    "transaction_date": "2026-03-01",
    "store": "Magnit",
    "category_id": 1,
    "type": "expense",
    "amount": 1500.00,
    "description": ""
  }
]</pre>
      <textarea v-model="raw" rows="10" placeholder="Paste JSON here…"></textarea>
      <p v-if="error" class="error">{{ error }}</p>
      <div class="actions">
        <button class="btn btn-primary" @click="submit" :disabled="loading">
          {{ loading ? 'Importing…' : 'Import' }}
        </button>
        <button class="btn" @click="emit('close')" style="background:#eee">Cancel</button>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { ref } from 'vue'
import { useTransactionStore } from '@/stores/transaction'

const props = defineProps<{ accountId: number }>()
const emit = defineEmits<{ saved: []; close: [] }>()

const txStore = useTransactionStore()
const raw = ref('')
const error = ref('')
const loading = ref(false)

async function submit() {
  error.value = ''
  let parsed: any[]
  try {
    parsed = JSON.parse(raw.value)
    if (!Array.isArray(parsed)) throw new Error('Expected a JSON array')
  } catch (e: any) {
    error.value = `Invalid JSON: ${e.message}`
    return
  }
  loading.value = true
  try {
    await txStore.bulkCreate(props.accountId, parsed)
    emit('saved')
  } catch (e: any) {
    error.value = e?.response?.data?.error ?? 'Import failed'
  } finally {
    loading.value = false
  }
}
</script>

<style scoped>
.modal-backdrop { position: fixed; inset: 0; background: rgba(0,0,0,.4); display: flex; align-items: center; justify-content: center; z-index: 1000; }
.modal { background: #fff; border-radius: 16px; padding: 28px; width: 520px; }
h2 { margin-bottom: 8px; font-size: 18px; }
.hint { font-size: 13px; color: #666; margin-bottom: 8px; }
.example { font-size: 12px; background: #f8f8f8; border-radius: 8px; padding: 10px; margin-bottom: 12px; overflow-x: auto; }
textarea { width: 100%; padding: 10px; border: 1px solid #ddd; border-radius: 8px; font-size: 13px; font-family: monospace; resize: vertical; }
.error { color: #dc2626; font-size: 13px; margin-top: 8px; }
.actions { display: flex; gap: 8px; margin-top: 16px; }
</style>
