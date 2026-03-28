import client from './client'

export interface Account {
  id: number
  person_id: number
  name: string
  type: 'checking' | 'savings' | 'credit' | 'cash'
  currency: string
  balance: number
  created_at: string
}

export const accountsApi = {
  listByPerson: (personId: number) => client.get<Account[]>(`/persons/${personId}/accounts`),
  getById: (id: number) => client.get<Account>(`/accounts/${id}`),
  create: (personId: number, data: Omit<Account, 'id' | 'person_id' | 'balance' | 'created_at'>) =>
    client.post<Account>(`/persons/${personId}/accounts`, data),
  update: (id: number, data: Partial<Account>) => client.put<Account>(`/accounts/${id}`, data),
  delete: (id: number) => client.delete(`/accounts/${id}`),
}
