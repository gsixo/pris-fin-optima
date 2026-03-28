import client from './client'

export interface Category {
  id: number
  name: string
  icon: string
  color: string
  is_system: boolean
}

export const categoriesApi = {
  list: () => client.get<Category[]>('/categories'),
  create: (data: { name: string; icon?: string; color?: string }) =>
    client.post<Category>('/categories', data),
}
