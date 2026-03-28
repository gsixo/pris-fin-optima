import { defineStore } from 'pinia'
import { ref } from 'vue'
import { accountsApi, type Account } from '@/api/accounts'

export const useAccountStore = defineStore('account', () => {
  const accounts = ref<Account[]>([])
  const currentAccount = ref<Account | null>(null)
  const loading = ref(false)

  async function fetchByPerson(personId: number) {
    loading.value = true
    try {
      const { data } = await accountsApi.listByPerson(personId)
      accounts.value = data
      if (!currentAccount.value && data.length > 0) {
        currentAccount.value = data[0] ?? null
      }
    } finally {
      loading.value = false
    }
  }

  async function create(personId: number, payload: Parameters<typeof accountsApi.create>[1]) {
    const { data } = await accountsApi.create(personId, payload)
    accounts.value.push(data)
    return data
  }

  async function update(id: number, payload: Partial<Account>) {
    const { data } = await accountsApi.update(id, payload)
    const idx = accounts.value.findIndex(a => a.id === id)
    if (idx !== -1) accounts.value[idx] = data
    if (currentAccount.value?.id === id) currentAccount.value = data
  }

  async function remove(id: number) {
    await accountsApi.delete(id)
    accounts.value = accounts.value.filter(a => a.id !== id)
    if (currentAccount.value?.id === id) currentAccount.value = accounts.value[0] ?? null

  }

  function select(account: Account) {
    currentAccount.value = account
  }

  return { accounts, currentAccount, loading, fetchByPerson, create, update, remove, select }
})
