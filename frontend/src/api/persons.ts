import client from './client'

export interface Person {
  id: number
  name: string
  email: string
  created_at: string
  updated_at: string
}

export const personsApi = {
  list: () => client.get<Person[]>('/persons'),
  getById: (id: number) => client.get<Person>(`/persons/${id}`),
  create: (data: { name: string; email: string }) => client.post<Person>('/persons', data),
}
