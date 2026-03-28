<template>
  <div>
    <h1>Dashboard</h1>

    <div v-if="!personStore.currentPerson" class="card">
      <p>No person selected. <RouterLink to="/accounts">Create one</RouterLink>.</p>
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
        <div class="card summary-card">
          <div class="summary-label">Active Offers</div>
          <div class="summary-value">{{ activeOffers }}</div>
        </div>
      </div>

      <div class="row-cards">
        <div class="card" style="flex:1">
          <div class="card-header">
            <span>Spending by Category</span>
            <MonthPicker :month="month" :year="year" @change="onMonthChange" />
          </div>
          <SpendingChart v-if="summary" :data="summary.by_category" />
          <p v-else-if="loading" style="color:#999;font-size:14px">Loading…</p>
        </div>

        <div class="card" style="width:300px">
          <div class="card-header">
            <span>Accounts</span>
            <RouterLink to="/accounts" class="btn btn-sm btn-primary">Manage</RouterLink>
          </div>
          <ul class="account-list">
            <li v-for="a in accountStore.accounts" :key="a.id">
              <span>{{ a.name }}</span>
              <strong>{{ fmt(a.balance) }} {{ a.currency }}</strong>
            </li>
          </ul>
        </div>
      </div>
    </template>
  </div>
</template>

<script setup lang="ts">
import { ref, computed, onMounted, watch } from 'vue'
import { RouterLink } from 'vue-router'
import { usePersonStore } from '@/stores/person'
import { useAccountStore } from '@/stores/account'
import { useOfferStore } from '@/stores/offer'
import { analyticsApi, type MonthlySummary } from '@/api/analytics'
import MonthPicker from '@/components/MonthPicker.vue'
import SpendingChart from '@/components/SpendingChart.vue'

const personStore = usePersonStore()
const accountStore = useAccountStore()
const offerStore = useOfferStore()

const now = new Date()
const month = ref(now.getMonth() + 1)
const year = ref(now.getFullYear())
const summary = ref<MonthlySummary | null>(null)
const loading = ref(false)

const activeOffers = computed(() => offerStore.offers.filter(o => o.status === 'active').length)

async function load() {
  const person = personStore.currentPerson
  if (!person) return
  loading.value = true
  try {
    const [s] = await Promise.all([
      analyticsApi.monthlySummary(person.id, month.value, year.value),
      accountStore.fetchByPerson(person.id),
      offerStore.fetchByPerson(person.id),
    ])
    summary.value = s.data
  } finally {
    loading.value = false
  }
}

function onMonthChange(m: number, y: number) {
  month.value = m
  year.value = y
}

function fmt(v?: number | null) {
  if (v == null) return '—'
  return new Intl.NumberFormat('ru-RU', { style: 'currency', currency: 'RUB', maximumFractionDigits: 0 }).format(v)
}

onMounted(load)
watch(() => personStore.currentPerson?.id, load)
watch([month, year], load)
</script>

<style scoped>
.summary-grid { display: grid; grid-template-columns: repeat(4, 1fr); gap: 16px; margin-bottom: 24px; }
.summary-card { text-align: center; }
.summary-label { font-size: 12px; color: #888; margin-bottom: 8px; }
.summary-value { font-size: 22px; font-weight: 700; }
.income { color: #16a34a; }
.expense { color: #dc2626; }
.row-cards { display: flex; gap: 16px; }
.card-header { display: flex; justify-content: space-between; align-items: center; margin-bottom: 16px; font-weight: 600; }
.account-list { list-style: none; }
.account-list li { display: flex; justify-content: space-between; padding: 10px 0; border-bottom: 1px solid #f0f0f0; font-size: 14px; }
</style>
