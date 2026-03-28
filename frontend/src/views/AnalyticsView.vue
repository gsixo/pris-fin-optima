<template>
  <div>
    <div style="display:flex;align-items:center;gap:16px;margin-bottom:24px">
      <h1 style="margin:0">Analytics</h1>
      <MonthPicker :month="month" :year="year" @change="onMonthChange" />
    </div>

    <div v-if="!personStore.currentPerson" class="card">
      <p>Select a person first.</p>
    </div>

    <template v-else>
      <div class="summary-grid">
        <div class="card summary-card">
          <div class="summary-label">Income</div>
          <div class="summary-value income">{{ fmt(summary?.total_income) }}</div>
        </div>
        <div class="card summary-card">
          <div class="summary-label">Expenses</div>
          <div class="summary-value expense">{{ fmt(summary?.total_expense) }}</div>
        </div>
        <div class="card summary-card">
          <div class="summary-label">Net</div>
          <div class="summary-value" :class="(summary?.net ?? 0) >= 0 ? 'income' : 'expense'">
            {{ fmt(summary?.net) }}
          </div>
        </div>
      </div>

      <div class="row-cards">
        <div class="card" style="flex:2">
          <div style="font-weight:600;margin-bottom:16px">Expenses by Category</div>
          <SpendingChart v-if="summary" :data="summary.by_category" />
          <p v-else style="color:#999;font-size:14px">{{ loading ? 'Loading…' : 'No data' }}</p>
        </div>

        <div class="card" style="flex:1">
          <div style="font-weight:600;margin-bottom:16px">Category Breakdown</div>
          <table v-if="summary">
            <thead><tr><th>Category</th><th>Transactions</th><th style="text-align:right">Total</th></tr></thead>
            <tbody>
              <tr v-for="c in sorted" :key="c.category_id">
                <td>
                  <span class="cat-dot" :style="{background: c.color}"></span>{{ c.category_name }}
                </td>
                <td>{{ c.count }}</td>
                <td style="text-align:right;font-weight:600">{{ fmt(c.total) }}</td>
              </tr>
            </tbody>
          </table>
        </div>
      </div>
    </template>
  </div>
</template>

<script setup lang="ts">
import { ref, computed, onMounted, watch } from 'vue'
import { usePersonStore } from '@/stores/person'
import { analyticsApi, type MonthlySummary } from '@/api/analytics'
import MonthPicker from '@/components/MonthPicker.vue'
import SpendingChart from '@/components/SpendingChart.vue'

const personStore = usePersonStore()
const now = new Date()
const month = ref(now.getMonth() + 1)
const year = ref(now.getFullYear())
const summary = ref<MonthlySummary | null>(null)
const loading = ref(false)

const sorted = computed(() =>
  summary.value ? [...summary.value.by_category].sort((a, b) => b.total - a.total) : []
)

function fmt(v?: number | null) {
  if (v == null) return '—'
  return new Intl.NumberFormat('ru-RU', { style: 'currency', currency: 'RUB', maximumFractionDigits: 0 }).format(v)
}

async function load() {
  const person = personStore.currentPerson
  if (!person) return
  loading.value = true
  try {
    const { data } = await analyticsApi.monthlySummary(person.id, month.value, year.value)
    summary.value = data
  } finally {
    loading.value = false
  }
}

function onMonthChange(m: number, y: number) { month.value = m; year.value = y }

onMounted(load)
watch(() => personStore.currentPerson?.id, load)
watch([month, year], load)
</script>

<style scoped>
.summary-grid { display: grid; grid-template-columns: repeat(3, 1fr); gap: 16px; margin-bottom: 24px; }
.summary-card { text-align: center; }
.summary-label { font-size: 12px; color: #888; margin-bottom: 8px; }
.summary-value { font-size: 22px; font-weight: 700; }
.income { color: #16a34a; }
.expense { color: #dc2626; }
.row-cards { display: flex; gap: 16px; }
.cat-dot { display: inline-block; width: 8px; height: 8px; border-radius: 50%; margin-right: 6px; }
</style>
