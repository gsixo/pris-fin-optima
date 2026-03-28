<template>
  <Bar v-if="chartData.datasets[0]!.data.length" :data="chartData" :options="options" style="max-height:280px" />
  <p v-else style="color:#999;font-size:14px">No expense data</p>
</template>

<script setup lang="ts">
import { computed } from 'vue'
import { Bar } from 'vue-chartjs'
import { Chart as ChartJS, CategoryScale, LinearScale, BarElement, Tooltip, Legend } from 'chart.js'
import type { CategorySummary } from '@/api/analytics'

ChartJS.register(CategoryScale, LinearScale, BarElement, Tooltip, Legend)

const props = defineProps<{ data: CategorySummary[] }>()

const sorted = computed(() => [...props.data].sort((a, b) => b.total - a.total))

const chartData = computed(() => ({
  labels: sorted.value.map(c => c.category_name),
  datasets: [{
    label: 'Expenses',
    data: sorted.value.map(c => c.total),
    backgroundColor: sorted.value.map(c => c.color || '#7c8cf8'),
    borderRadius: 6,
  }],
}))

const options = {
  responsive: true,
  plugins: { legend: { display: false } },
  scales: { y: { beginAtZero: true } },
}
</script>
