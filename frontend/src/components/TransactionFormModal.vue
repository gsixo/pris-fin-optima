<template>
  <div class="modal-backdrop" @click.self="emit('close')">
    <div class="modal">
      <h2>New Transaction</h2>
      <form @submit.prevent="submit">
        <div class="field">
          <label>Date</label>
          <input type="date" v-model="form.transaction_date" required />
        </div>
        <div class="field">
          <label>Store</label>
          <input v-model="form.store" required placeholder="e.g. Magnit" />
        </div>
        <div class="field">
          <label>Category</label>
          <select v-model="form.category_id" required>
            <option v-for="c in categoryStore.categories" :key="c.id" :value="c.id">{{ c.name }}</option>
          </select>
        </div>
        <div class="field">
          <label>Type</label>
          <select v-model="form.type">
            <option value="expense">Expense</option>
            <option value="income">Income</option>
          </select>
        </div>
        <div class="field">
          <label>Amount</label>
          <input type="number" v-model.number="form.amount" required min="0.01" step="0.01" />
        </div>
        <div class="field">
          <label>Description</label>
          <input v-model="form.description" placeholder="Optional" />
        </div>
        <div class="actions">
          <button type="submit" class="btn btn-primary">Save</button>
          <button type="button" class="btn" @click="emit('close')" style="background:#eee">Cancel</button>
        </div>
      </form>
    </div>
  </div>
</template>

<script setup lang="ts">
import { reactive } from 'vue'
import { useCategoryStore } from '@/stores/category'
import { useTransactionStore } from '@/stores/transaction'

const props = defineProps<{ accountId: number }>()
const emit = defineEmits<{ saved: []; close: [] }>()

const categoryStore = useCategoryStore()
const txStore = useTransactionStore()

const today = new Date().toISOString().split('T')[0] as string
const form = reactive<{
  transaction_date: string
  store: string
  category_id: number
  type: 'expense' | 'income'
  amount: number
  description: string
}>({
  transaction_date: today,
  store: '',
  category_id: categoryStore.categories[0]?.id ?? 1,
  type: 'expense',
  amount: 0,
  description: '',
})

async function submit() {
  await txStore.create(props.accountId, { ...form })
  emit('saved')
}
</script>

<style scoped>
.modal-backdrop { position: fixed; inset: 0; background: rgba(0,0,0,.4); display: flex; align-items: center; justify-content: center; z-index: 1000; }
.modal { background: #fff; border-radius: 16px; padding: 28px; width: 400px; }
h2 { margin-bottom: 20px; font-size: 18px; }
.field { margin-bottom: 14px; }
.field label { display: block; font-size: 13px; color: #666; margin-bottom: 4px; }
.field input, .field select { width: 100%; padding: 8px 10px; border: 1px solid #ddd; border-radius: 8px; font-size: 14px; }
.actions { display: flex; gap: 8px; margin-top: 20px; }
</style>
