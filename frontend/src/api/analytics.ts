import client from './client'

export interface StoreSummary {
  store: string
  total: number
  count: number
}

export interface CategorySummary {
  category_id: number
  category_name: string
  color: string
  icon: string
  total: number
  count: number
  stores: StoreSummary[]
}

export interface MonthlySummary {
  year: number
  month: number
  total_income: number
  total_expense: number
  net: number
  by_category: CategorySummary[]
}

export const analyticsApi = {
  monthlySummary: (personId: number, month?: number, year?: number) =>
    client.get<MonthlySummary>(`/persons/${personId}/analytics/summary`, { params: { month, year } }),
}
