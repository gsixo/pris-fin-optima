import client from './client'
import type { Category } from './categories'

export interface Offer {
  id: number
  person_id: number
  category_id: number | null
  title: string
  description: string
  potential_savings: number | null
  status: 'active' | 'dismissed' | 'applied'
  period_start: string
  period_end: string
  generated_at: string
  category?: Category
}

export const offersApi = {
  listByPerson: (personId: number) => client.get<Offer[]>(`/persons/${personId}/offers`),
  generate: (personId: number, month?: number, year?: number) =>
    client.post<Offer[]>(`/persons/${personId}/offers/generate`, null, { params: { month, year } }),
  updateStatus: (id: number, status: Offer['status']) =>
    client.put<Offer>(`/offers/${id}`, { status }),
}
