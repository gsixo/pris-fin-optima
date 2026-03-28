<template>
  <div class="cat-filter">
    <button class="cf-toggle" @click="open = !open">
      Categories <span v-if="modelValue.length">({{ modelValue.length }})</span> ▾
    </button>
    <div v-if="open" class="cf-dropdown">
      <label v-for="c in categoryStore.categories" :key="c.id" class="cf-item">
        <input type="checkbox" :value="c.id" v-model="selected" />
        <span class="cf-dot" :style="{background: c.color}"></span>
        {{ c.name }}
      </label>
    </div>
  </div>
</template>

<script setup lang="ts">
import { ref, computed } from 'vue'
import { useCategoryStore } from '@/stores/category'

const props = defineProps<{ modelValue: number[] }>()
const emit = defineEmits<{ 'update:modelValue': [v: number[]] }>()

const categoryStore = useCategoryStore()
const open = ref(false)

const selected = computed({
  get: () => props.modelValue,
  set: (v) => emit('update:modelValue', v),
})
</script>

<style scoped>
.cat-filter { position: relative; }
.cf-toggle { padding: 6px 12px; border: 1px solid #ddd; border-radius: 8px; background: #fff; cursor: pointer; font-size: 13px; }
.cf-dropdown { position: absolute; top: 110%; left: 0; z-index: 100; background: #fff; border: 1px solid #ddd; border-radius: 8px; box-shadow: 0 4px 12px rgba(0,0,0,.1); padding: 8px 0; min-width: 180px; }
.cf-item { display: flex; align-items: center; gap: 8px; padding: 6px 12px; cursor: pointer; font-size: 13px; }
.cf-item:hover { background: #f5f5f5; }
.cf-dot { width: 10px; height: 10px; border-radius: 50%; flex-shrink: 0; }
</style>
