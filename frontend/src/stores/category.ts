import { defineStore } from 'pinia'
import { ref } from 'vue'
import { categoriesApi, type Category } from '@/api/categories'

export const useCategoryStore = defineStore('category', () => {
  const categories = ref<Category[]>([])
  const loaded = ref(false)

  async function fetchList() {
    if (loaded.value) return
    const { data } = await categoriesApi.list()
    categories.value = data
    loaded.value = true
  }

  function getById(id: number) {
    return categories.value.find(c => c.id === id)
  }

  return { categories, loaded, fetchList, getById }
})
