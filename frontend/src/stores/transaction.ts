import { defineStore } from 'pinia'
import { ref, reactive } from 'vue'
import { transactionsApi, type Transaction, type TransactionFilter } from '@/api/transactions'

export const useTransactionStore = defineStore('transaction', () => {
  const transactions = ref<Transaction[]>([])
  const total = ref(0)
  const loading = ref(false)

  const filter = reactive<TransactionFilter>({
    page: 1,
    limit: 50,
    sort_by: 'transaction_date',
    sort_order: 'desc',
  })

  async function fetchByAccount(accountId: number) {
    loading.value = true
    try {
      const { data } = await transactionsApi.list(accountId, { ...filter })
      transactions.value = data.data
      total.value = data.total
    } finally {
      loading.value = false
    }
  }

  async function create(accountId: number, payload: Parameters<typeof transactionsApi.create>[1]) {
    const { data } = await transactionsApi.create(accountId, payload)
    transactions.value.unshift(data)
    total.value++
    return data
  }

  async function bulkCreate(accountId: number, items: Parameters<typeof transactionsApi.bulkCreate>[1]) {
    const { data } = await transactionsApi.bulkCreate(accountId, items)
    return data
  }

  async function remove(id: number) {
    await transactionsApi.delete(id)
    transactions.value = transactions.value.filter(t => t.id !== id)
    total.value--
  }

  function setFilter(partial: Partial<TransactionFilter>) {
    Object.assign(filter, partial)
  }

  return { transactions, total, loading, filter, fetchByAccount, create, bulkCreate, remove, setFilter }
})
