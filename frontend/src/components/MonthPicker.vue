<template>
  <div class="month-picker">
    <button @click="prev" class="mp-btn">‹</button>
    <span class="mp-label">{{ label }}</span>
    <button @click="next" class="mp-btn">›</button>
  </div>
</template>

<script setup lang="ts">
import { computed } from 'vue'

const props = defineProps<{ month: number; year: number }>()
const emit = defineEmits<{ change: [month: number, year: number] }>()

const label = computed(() => {
  return new Date(props.year, props.month - 1).toLocaleDateString('ru-RU', { month: 'long', year: 'numeric' })
})

function prev() {
  let m = props.month - 1, y = props.year
  if (m < 1) { m = 12; y-- }
  emit('change', m, y)
}

function next() {
  let m = props.month + 1, y = props.year
  if (m > 12) { m = 1; y++ }
  emit('change', m, y)
}
</script>

<style scoped>
.month-picker { display: flex; align-items: center; gap: 8px; }
.mp-label { font-size: 14px; font-weight: 500; min-width: 130px; text-align: center; }
.mp-btn { background: none; border: 1px solid #ddd; border-radius: 6px; padding: 2px 8px; cursor: pointer; font-size: 16px; line-height: 1.4; }
.mp-btn:hover { background: #f5f5f5; }
</style>
