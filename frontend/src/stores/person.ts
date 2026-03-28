import { defineStore } from 'pinia'
import { ref } from 'vue'
import { personsApi, type Person } from '@/api/persons'

export const usePersonStore = defineStore('person', () => {
  const currentPerson = ref<Person | null>(null)
  const persons = ref<Person[]>([])
  const loading = ref(false)

  async function fetchList() {
    loading.value = true
    try {
      const { data } = await personsApi.list()
      persons.value = data
      if (!currentPerson.value && data.length > 0) {
        currentPerson.value = data[0] ?? null
      }
    } finally {
      loading.value = false
    }
  }

  async function create(name: string, email: string) {
    const { data } = await personsApi.create({ name, email })
    persons.value.push(data)
    if (!currentPerson.value) currentPerson.value = data
    return data
  }

  function select(person: Person) {
    currentPerson.value = person
  }

  return { currentPerson, persons, loading, fetchList, create, select }
})
