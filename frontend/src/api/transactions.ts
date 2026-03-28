import client from './client'
import type { Category } from './categories'

export interface Transaction {
  id: number
  account_id: number
  category_id: number
  store: string
  amount: number
  type: 'income' | 'expense'
  transaction_date: string
  description: string
  created_at: string
  category?: Category
}

export interface TransactionFilter {
  category_id?: number
  month?: number
  year?: number
  start_date?: string
  end_date?: string
  type?: 'income' | 'expense'
  sort_by?: 'transaction_date' | 'amount' | 'store'
  sort_order?: 'asc' | 'desc'
  page?: number
  limit?: number
}

export interface TransactionListResponse {
  data: Transaction[]
  total: number
}

export const transactionsApi = {
  list: (accountId: number, filter: TransactionFilter = {}) =>
    client.get<TransactionListResponse>(`/accounts/${accountId}/transactions`, { params: filter }),
  create: (accountId: number, data: Omit<Transaction, 'id' | 'account_id' | 'created_at' | 'category'>) =>
    client.post<Transaction>(`/accounts/${accountId}/transactions`, data),
  bulkCreate: (accountId: number, transactions: Omit<Transaction, 'id' | 'account_id' | 'created_at' | 'category'>[]) =>
    client.post(`/accounts/${accountId}/transactions/bulk`, { transactions }),
  delete: (id: number) => client.delete(`/transactions/${id}`),
}
