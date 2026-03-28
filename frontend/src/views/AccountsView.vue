<template>
  <div>
    <h1>Accounts</h1>

    <div v-if="!personStore.currentPerson" class="card">
      <p style="margin-bottom:16px">No person yet. Create one to start.</p>
      <form @submit.prevent="createPerson" style="display:flex;gap:8px">
        <input v-model="newName" placeholder="Name" required style="flex:1;padding:8px;border:1px solid #ddd;border-radius:8px" />
        <input v-model="newEmail" type="email" placeholder="Email" required style="flex:1;padding:8px;border:1px solid #ddd;border-radius:8px" />
        <button type="submit" class="btn btn-primary">Create</button>
      </form>
    </div>

    <template v-else>
      <div class="card">
        <div style="display:flex;justify-content:space-between;align-items:center;margin-bottom:16px">
          <span style="font-weight:600">{{ personStore.currentPerson.name }}'s accounts</span>
          <button class="btn btn-primary" @click="showForm = !showForm">+ Add account</button>
        </div>

        <form v-if="showForm" @submit.prevent="createAccount" class="inline-form">
          <input v-model="form.name" placeholder="Account name" required />
          <select v-model="form.type">
            <option value="checking">Checking</option>
            <option value="savings">Savings</option>
            <option value="credit">Credit</option>
            <option value="cash">Cash</option>
          </select>
          <input v-model="form.currency" placeholder="Currency" maxlength="3" style="width:80px" />
          <button type="submit" class="btn btn-primary btn-sm">Save</button>
          <button type="button" class="btn btn-sm" @click="showForm = false" style="background:#eee">Cancel</button>
        </form>

        <table>
          <thead>
            <tr>
              <th>Name</th><th>Type</th><th>Currency</th><th>Balance</th><th></th>
            </tr>
          </thead>
          <tbody>
            <tr v-for="a in accountStore.accounts" :key="a.id">
              <td>{{ a.name }}</td>
              <td>{{ a.type }}</td>
              <td>{{ a.currency }}</td>
              <td>{{ a.balance.toLocaleString() }}</td>
              <td>
                <RouterLink :to="`/accounts/${a.id}/transactions`" class="btn btn-sm btn-primary">Transactions</RouterLink>
                <button class="btn btn-sm btn-danger" style="margin-left:8px" @click="remove(a.id)">Delete</button>
              </td>
            </tr>
            <tr v-if="accountStore.accounts.length === 0">
              <td colspan="5" style="color:#999;text-align:center">No accounts yet</td>
            </tr>
          </tbody>
        </table>
      </div>
    </template>
  </div>
</template>

<script setup lang="ts">
import { ref, reactive, onMounted, watch } from 'vue'
import { RouterLink } from 'vue-router'
import { usePersonStore } from '@/stores/person'
import { useAccountStore } from '@/stores/account'

const personStore = usePersonStore()
const accountStore = useAccountStore()

const showForm = ref(false)
const newName = ref('')
const newEmail = ref('')
const form = reactive({ name: '', type: 'checking' as const, currency: 'RUB' })

async function createPerson() {
  await personStore.create(newName.value, newEmail.value)
  newName.value = ''
  newEmail.value = ''
}

async function createAccount() {
  if (!personStore.currentPerson) return
  await accountStore.create(personStore.currentPerson.id, { ...form })
  Object.assign(form, { name: '', type: 'checking', currency: 'RUB' })
  showForm.value = false
}

async function remove(id: number) {
  if (confirm('Delete this account?')) await accountStore.remove(id)
}

onMounted(() => {
  if (personStore.currentPerson) accountStore.fetchByPerson(personStore.currentPerson.id)
})
watch(() => personStore.currentPerson?.id, id => {
  if (id) accountStore.fetchByPerson(id)
})
</script>

<style scoped>
.inline-form { display: flex; gap: 8px; margin-bottom: 16px; align-items: center; }
.inline-form input, .inline-form select { padding: 6px 10px; border: 1px solid #ddd; border-radius: 8px; font-size: 14px; }
</style>
