<script setup>
import { ref, reactive } from 'vue'
import { useRouter } from 'vue-router'
import { useAuthStore } from '../store/auth'

const router = useRouter()
const authStore = useAuthStore()

const username = ref('')
const password = ref('')
const errors = reactive({
  username: '',
  password: '',
  general: ''
})

const handleLogin = async () => {
  errors.username = ''
  errors.password = ''
  errors.general = ''
  let isValid = true

  if (!username.value.trim()) {
    errors.username = 'Username tidak boleh kosong.'
    isValid = false
  }

  if (!password.value.trim()) {
    errors.password = 'Password tidak boleh kosong.'
    isValid = false
  }

  if (!isValid) return

  try {
    await authStore.login(username.value, password.value)

    switch (authStore.role) {
      case 1:
        router.push('/auditor')
        break
      case 2:
        router.push('/vendor')
        break
      case 3:
        router.push('/sekolah')
        break
      case 4:
        router.push('/kurir')
        break
      default:
        errors.general = 'Role tidak dikenali sistem.'
    }
  } catch (error) {
    errors.general = error.message
  }
}
</script>

<template>
  <div class="min-h-screen flex items-center justify-center bg-gray-50 px-4">
    <div class="max-w-md w-full bg-white p-8 rounded-xl shadow-lg border border-gray-100">

      <div class="text-center mb-8">
        <h1 class="text-3xl font-bold text-emerald-600 mb-2">AmanahGizi</h1>
        <p class="text-gray-500 text-sm">Platform Terintegrasi Distribusi MBG</p>
      </div>

      <div v-if="errors.general" class="mb-4 p-3 bg-red-50 text-red-600 text-sm rounded-lg text-center">
        {{ errors.general }}
      </div>

      <form @submit.prevent="handleLogin" class="space-y-5">
        <div>
          <label class="block text-sm font-medium text-gray-700 mb-1">Username</label>
          <input
              v-model="username"
              type="text"
              placeholder="Ketik: admin / vendor / sekolah / kurir"
              class="w-full px-4 py-2 border rounded-lg focus:ring-2 focus:ring-emerald-500 focus:border-emerald-500 outline-none transition-all"
              :class="{'border-red-500': errors.username}"
          />
          <span v-if="errors.username" class="text-red-500 text-xs mt-1 block">{{ errors.username }}</span>
        </div>

        <div>
          <label class="block text-sm font-medium text-gray-700 mb-1">Password</label>
          <input
              v-model="password"
              type="password"
              placeholder="Ketik apa saja untuk dummy"
              class="w-full px-4 py-2 border rounded-lg focus:ring-2 focus:ring-emerald-500 focus:border-emerald-500 outline-none transition-all"
              :class="{'border-red-500': errors.password}"
          />
          <span v-if="errors.password" class="text-red-500 text-xs mt-1 block">{{ errors.password }}</span>
        </div>

        <button
            type="submit"
            class="w-full bg-emerald-600 text-white font-semibold py-2.5 rounded-lg hover:bg-emerald-700 transition-colors mt-4">
          Masuk Sistem
        </button>
      </form>

    </div>
  </div>
</template>


