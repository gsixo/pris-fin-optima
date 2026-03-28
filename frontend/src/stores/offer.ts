import { defineStore } from 'pinia'
import { ref } from 'vue'
import { offersApi, type Offer } from '@/api/offers'

export const useOfferStore = defineStore('offer', () => {
  const offers = ref<Offer[]>([])
  const loading = ref(false)
  const generating = ref(false)

  async function fetchByPerson(personId: number) {
    loading.value = true
    try {
      const { data } = await offersApi.listByPerson(personId)
      offers.value = data
    } finally {
      loading.value = false
    }
  }

  async function generate(personId: number, month?: number, year?: number) {
    generating.value = true
    try {
      const { data } = await offersApi.generate(personId, month, year)
      offers.value = [...data, ...offers.value]
      return data
    } finally {
      generating.value = false
    }
  }

  async function updateStatus(id: number, status: Offer['status']) {
    const { data } = await offersApi.updateStatus(id, status)
    const idx = offers.value.findIndex(o => o.id === id)
    if (idx !== -1) offers.value[idx] = data
  }

  return { offers, loading, generating, fetchByPerson, generate, updateStatus }
})
