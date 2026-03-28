<template>
  <div class="app">
    <nav class="sidebar">
      <div class="sidebar-brand">FinOptima</div>

      <div v-if="personStore.persons.length > 0" class="person-selector">
        <select :value="personStore.currentPerson?.id" @change="onPersonChange">
          <option v-for="p in personStore.persons" :key="p.id" :value="p.id">
            {{ p.name }}
          </option>
        </select>
      </div>

      <ul class="nav-links">
        <li><RouterLink to="/">Dashboard</RouterLink></li>
        <li><RouterLink to="/accounts">Accounts</RouterLink></li>
        <li><RouterLink to="/analytics">Analytics</RouterLink></li>
        <li><RouterLink to="/offers">Offers</RouterLink></li>
      </ul>
    </nav>

    <main class="main-content">
      <RouterView />
    </main>
  </div>
</template>

<script setup lang="ts">
import { onMounted } from 'vue'
import { RouterView, RouterLink } from 'vue-router'
import { usePersonStore } from '@/stores/person'
import { useCategoryStore } from '@/stores/category'

const personStore = usePersonStore()
const categoryStore = useCategoryStore()

onMounted(async () => {
  await Promise.all([personStore.fetchList(), categoryStore.fetchList()])
})

function onPersonChange(e: Event) {
  const id = Number((e.target as HTMLSelectElement).value)
  const person = personStore.persons.find(p => p.id === id)
  if (person) personStore.select(person)
}
</script>

<style>
* { box-sizing: border-box; margin: 0; padding: 0; }
body { font-family: -apple-system, BlinkMacSystemFont, 'Segoe UI', sans-serif; background: #f5f7fa; color: #333; }
.app { display: flex; min-height: 100vh; }
.sidebar { width: 220px; background: #1a1f36; color: #fff; display: flex; flex-direction: column; padding: 24px 0; flex-shrink: 0; }
.sidebar-brand { font-size: 20px; font-weight: 700; padding: 0 24px 24px; color: #7c8cf8; }
.person-selector { padding: 0 16px 16px; }
.person-selector select { width: 100%; padding: 6px 8px; border-radius: 6px; border: 1px solid #333; background: #2d3452; color: #fff; font-size: 13px; }
.nav-links { list-style: none; }
.nav-links li a { display: block; padding: 12px 24px; color: #8b92b3; text-decoration: none; font-size: 14px; transition: all 0.15s; }
.nav-links li a:hover, .nav-links li a.router-link-active { color: #fff; background: #2d3452; }
.main-content { flex: 1; padding: 32px; overflow-y: auto; }
h1 { font-size: 22px; font-weight: 600; margin-bottom: 24px; }
.card { background: #fff; border-radius: 12px; padding: 20px; box-shadow: 0 1px 4px rgba(0,0,0,.08); }
.btn { padding: 8px 16px; border-radius: 8px; border: none; cursor: pointer; font-size: 14px; font-weight: 500; }
.btn-primary { background: #7c8cf8; color: #fff; }
.btn-primary:hover { background: #6c7cf0; }
.btn-danger { background: #ef4444; color: #fff; }
.btn-sm { padding: 4px 10px; font-size: 12px; }
table { width: 100%; border-collapse: collapse; }
th, td { padding: 10px 12px; text-align: left; border-bottom: 1px solid #f0f0f0; font-size: 14px; }
th { font-weight: 600; color: #666; background: #fafafa; }
.badge { display: inline-block; padding: 2px 8px; border-radius: 12px; font-size: 12px; font-weight: 500; }
.badge-income { background: #d1fae5; color: #065f46; }
.badge-expense { background: #fee2e2; color: #991b1b; }
</style>
