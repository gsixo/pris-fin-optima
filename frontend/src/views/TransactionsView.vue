<template>
  <div>
    <div style="display:flex;align-items:center;gap:12px;margin-bottom:24px">
      <h1 style="margin:0">Transactions</h1>
      <span style="color:#888;font-size:14px" v-if="account">{{ account.name }}</span>
    </div>

    <div class="card" style="margin-bottom:16px">
      <div class="filters">
        <MonthPicker :month="month" :year="year" @change="onMonthChange" />
        <CategoryFilter v-model="selectedCategories" />
        <select v-model="txStore.filter.sort_by" @change="reload" style="padding:6px 10px;border:1px solid #ddd;border-radius:8px;font-size:13px">
          <option value="transaction_date">Sort by date</option>
          <option value="amount">Sort by amount</option>
          <option value="store">Sort by store</option>
        </select>
        <button class="btn btn-sm" :class="txStore.filter.sort_order==='asc'?'btn-primary':''" @click="toggleOrder" style="background:#eee">
          {{ txStore.filter.sort_order === 'asc' ? '↑ Asc' : '↓ Desc' }}
        </button>
        <button class="btn btn-primary btn-sm" @click="showCreate = true">+ Add</button>
        <button class="btn btn-sm" @click="showBulk = true" style="background:#eee">Bulk import</button>
      </div>
    </div>

    <div class="card">
      <table>
        <thead>
          <tr>
            <th>Date</th><th>Store</th><th>Category</th><th>Type</th><th style="text-align:right">Amount</th><th></th>
          </tr>
        </thead>
        <tbody>
          <tr v-for="tx in txStore.transactions" :key="tx.id">
            <td>{{ fmtDate(tx.transaction_date) }}</td>
            <td>{{ tx.store }}</td>
            <td>
              <span class="cat-dot" :style="{background: tx.category?.color ?? '#ccc'}"></span>
              {{ tx.category?.name ?? '—' }}
            </td>
            <td><span class="badge" :class="tx.type === 'income' ? 'badge-income' : 'badge-expense'">{{ tx.type }}</span></td>
            <td style="text-align:right;font-weight:600">{{ fmtAmt(tx.amount, tx.type) }}</td>
            <td>
              <button class="btn btn-sm btn-danger" @click="remove(tx.id)">×</button>
            </td>
          </tr>
          <tr v-if="txStore.transactions.length === 0">
            <td colspan="6" style="text-align:center;color:#999">No transactions</td>
          </tr>
        </tbody>
      </table>

      <div v-if="txStore.total > txStore.filter.limit!" class="pagination">
        <button class="btn btn-sm" :disabled="txStore.filter.page === 1" @click="prevPage" style="background:#eee">Prev</button>
        <span>{{ txStore.filter.page }} / {{ totalPages }}</span>
        <button class="btn btn-sm" :disabled="txStore.filter.page === totalPages" @click="nextPage" style="background:#eee">Next</button>
      </div>
    </div>

    <!-- Create modal -->
    <TransactionFormModal
      v-if="showCreate"
      :account-id="accountId"
      @saved="onSaved"
      @close="showCreate = false"
    />

    <!-- Bulk import modal -->
    <BulkImportModal
      v-if="showBulk"
      :account-id="accountId"
      @saved="onBulkSaved"
      @close="showBulk = false"
    />
  </div>
</template>

<script setup lang="ts">
import { ref, computed, onMounted, watch } from 'vue'
import { useRoute } from 'vue-router'
import { useTransactionStore } from '@/stores/transaction'
import { accountsApi, type Account } from '@/api/accounts'
import MonthPicker from '@/components/MonthPicker.vue'
import CategoryFilter from '@/components/CategoryFilter.vue'
import TransactionFormModal from '@/components/TransactionFormModal.vue'
import BulkImportModal from '@/components/BulkImportModal.vue'

const route = useRoute()
const txStore = useTransactionStore()
const accountId = computed(() => Number(route.params.id))
const account = ref<Account | null>(null)

const now = new Date()
const month = ref(now.getMonth() + 1)
const year = ref(now.getFullYear())
const selectedCategories = ref<number[]>([])
const showCreate = ref(false)
const showBulk = ref(false)

const totalPages = computed(() => Math.ceil(txStore.total / (txStore.filter.limit ?? 50)))

async function reload() {
  txStore.setFilter({
    month: month.value,
    year: year.value,
    category_id: selectedCategories.value.length === 1 ? selectedCategories.value[0] : undefined,
  })
  await txStore.fetchByAccount(accountId.value)
}

function onMonthChange(m: number, y: number) {
  month.value = m; year.value = y; reload()
}

function toggleOrder() {
  txStore.setFilter({ sort_order: txStore.filter.sort_order === 'asc' ? 'desc' : 'asc' })
  reload()
}

function prevPage() { txStore.setFilter({ page: (txStore.filter.page ?? 1) - 1 }); reload() }
function nextPage() { txStore.setFilter({ page: (txStore.filter.page ?? 1) + 1 }); reload() }

async function remove(id: number) {
  if (confirm('Delete transaction?')) await txStore.remove(id)
}

function onSaved() { showCreate.value = false; reload() }
function onBulkSaved() { showBulk.value = false; reload() }

function fmtDate(d: string) { return new Date(d).toLocaleDateString('ru-RU') }
function fmtAmt(v: number, type: string) {
  const fmt = new Intl.NumberFormat('ru-RU', { maximumFractionDigits: 2 }).format(v)
  return type === 'expense' ? `−${fmt}` : `+${fmt}`
}

onMounted(async () => {
  const { data } = await accountsApi.getById(accountId.value)
  account.value = data
  reload()
})
watch(selectedCategories, reload, { deep: true })
</script>

<style scoped>
.filters { display: flex; gap: 8px; align-items: center; flex-wrap: wrap; }
.cat-dot { display: inline-block; width: 8px; height: 8px; border-radius: 50%; margin-right: 6px; }
.pagination { display: flex; gap: 12px; align-items: center; justify-content: center; margin-top: 16px; font-size: 14px; }
</style>
