<template>
  <div>
    <div style="display:flex;align-items:center;gap:16px;margin-bottom:24px">
      <h1 style="margin:0">Advisor Offers</h1>
      <MonthPicker :month="month" :year="year" @change="onMonthChange" />
      <button class="btn btn-primary" :disabled="offerStore.generating" @click="generate">
        {{ offerStore.generating ? 'Analyzing…' : '✦ Generate advice' }}
      </button>
    </div>

    <div v-if="!personStore.currentPerson" class="card"><p>Select a person first.</p></div>

    <div v-else-if="offerStore.loading" style="color:#999">Loading…</div>

    <div v-else-if="offerStore.offers.length === 0" class="card" style="text-align:center;color:#999">
      No offers yet. Click "Generate advice" to analyze your spending.
    </div>

    <div v-else class="offers-grid">
      <div v-for="offer in offerStore.offers" :key="offer.id" class="offer-card card" :class="`status-${offer.status}`">
        <div class="offer-header">
          <span class="offer-title">{{ offer.title }}</span>
          <span class="offer-status-badge" :class="`badge-${offer.status}`">{{ offer.status }}</span>
        </div>
        <p class="offer-desc">{{ offer.description }}</p>
        <div class="offer-footer">
          <span v-if="offer.potential_savings" class="savings">
            Potential savings: {{ fmt(offer.potential_savings) }}
          </span>
          <span v-if="offer.category" class="cat-tag">{{ offer.category.name }}</span>
          <div class="offer-actions" v-if="offer.status === 'active'">
            <button class="btn btn-sm btn-primary" @click="updateStatus(offer.id, 'applied')">Applied</button>
            <button class="btn btn-sm" @click="updateStatus(offer.id, 'dismissed')" style="background:#eee">Dismiss</button>
          </div>
        </div>
        <div class="offer-period">{{ fmtPeriod(offer.period_start, offer.period_end) }}</div>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { ref, onMounted, watch } from 'vue'
import { usePersonStore } from '@/stores/person'
import { useOfferStore } from '@/stores/offer'
import type { Offer } from '@/api/offers'
import MonthPicker from '@/components/MonthPicker.vue'

const personStore = usePersonStore()
const offerStore = useOfferStore()

const now = new Date()
const month = ref(now.getMonth() + 1)
const year = ref(now.getFullYear())

function onMonthChange(m: number, y: number) { month.value = m; year.value = y }

async function generate() {
  const person = personStore.currentPerson
  if (!person) return
  try {
    await offerStore.generate(person.id, month.value, year.value)
  } catch (e: any) {
    alert(e?.response?.data?.error ?? 'Error generating offers')
  }
}

async function updateStatus(id: number, status: Offer['status']) {
  await offerStore.updateStatus(id, status)
}

function fmt(v: number) {
  return new Intl.NumberFormat('ru-RU', { style: 'currency', currency: 'RUB', maximumFractionDigits: 0 }).format(v)
}

function fmtPeriod(start: string, end: string) {
  const s = new Date(start).toLocaleDateString('ru-RU', { month: 'long', year: 'numeric' })
  return `Period: ${s}`
}

onMounted(() => {
  if (personStore.currentPerson) offerStore.fetchByPerson(personStore.currentPerson.id)
})
watch(() => personStore.currentPerson?.id, id => {
  if (id) offerStore.fetchByPerson(id)
})
</script>

<style scoped>
.offers-grid { display: grid; grid-template-columns: repeat(auto-fill, minmax(320px, 1fr)); gap: 16px; }
.offer-card { border-left: 4px solid #7c8cf8; }
.offer-card.status-dismissed { opacity: 0.6; border-color: #ccc; }
.offer-card.status-applied { border-color: #16a34a; }
.offer-header { display: flex; justify-content: space-between; align-items: flex-start; margin-bottom: 8px; }
.offer-title { font-weight: 600; font-size: 15px; }
.offer-desc { font-size: 14px; color: #555; line-height: 1.5; margin-bottom: 12px; }
.offer-footer { display: flex; gap: 8px; align-items: center; flex-wrap: wrap; }
.savings { font-size: 13px; font-weight: 600; color: #16a34a; }
.cat-tag { font-size: 12px; background: #f0f0f0; padding: 2px 8px; border-radius: 12px; }
.offer-actions { display: flex; gap: 6px; margin-left: auto; }
.offer-period { font-size: 11px; color: #aaa; margin-top: 10px; }
.badge-active { background: #dbeafe; color: #1d4ed8; }
.badge-dismissed { background: #f3f4f6; color: #6b7280; }
.badge-applied { background: #d1fae5; color: #065f46; }
</style>
