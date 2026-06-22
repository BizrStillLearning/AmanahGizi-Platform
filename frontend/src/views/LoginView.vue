<script setup>
import { ref, reactive } from 'vue'
import { useRouter } from 'vue-router'
import { useAuthStore } from '../store/auth'

const router = useRouter()
const authStore = useAuthStore()

const username = ref('')
const password = ref('')
const isSubmitting = ref(false)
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
    errors.username = 'Username wajib diisi.'
    isValid = false
  }

  if (!password.value.trim()) {
    errors.password = 'Kata sandi wajib diisi.'
    isValid = false
  }

  if (!isValid) return

  isSubmitting.value = true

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
        errors.general = 'Otoritas akses tidak dikenali oleh sistem.'
    }
  } catch (error) {
    errors.general = error.message || 'Kredensial tidak valid. Silakan periksa kembali.'
  } finally {
    isSubmitting.value = false
  }
}
</script>

<template>
  <div class="min-h-screen flex items-center justify-center bg-gray-50 dark:bg-[#121212] px-4 sm:px-6 transition-colors duration-300">
    <div class="max-w-md w-full bg-white dark:bg-amanah-card p-8 sm:p-10 rounded-2xl shadow-xl border border-gray-200 dark:border-gray-800 transition-colors duration-300">

      <div class="flex items-center justify-center mb-4 leading-none">
        <img src="../assets/img.png" class="h-12 block" />
        <img src="../assets/img_1.png" class="h-12 block ml-2" />
      </div>

      <div v-if="errors.general" class="mb-6 p-4 bg-red-50 dark:bg-red-900/20 border-l-4 border-red-500 text-red-700 dark:text-red-400 text-sm font-medium rounded-r-lg">
        {{ errors.general }}
      </div>

      <form @submit.prevent="handleLogin" class="space-y-6">
        <div>
          <label class="block text-sm font-bold text-gray-700 dark:text-gray-300 mb-2">Nama Pengguna</label>
          <input
              v-model="username"
              type="text"
              placeholder="Username"
              class="w-full px-4 py-3 bg-gray-50 dark:bg-[#1e1e1e] border border-gray-300 dark:border-gray-600 text-gray-900 dark:text-white rounded-xl focus:ring-2 focus:ring-emerald-500 focus:border-emerald-500 outline-none transition-all placeholder-gray-400 dark:placeholder-gray-500"
              :class="{'border-red-500 focus:ring-red-500 focus:border-red-500': errors.username}"
              :disabled="isSubmitting"
          />
          <span v-if="errors.username" class="text-red-500 text-xs mt-1.5 font-medium block">{{ errors.username }}</span>
        </div>

        <div>
          <label class="block text-sm font-bold text-gray-700 dark:text-gray-300 mb-2">Kata Sandi</label>
          <input
              v-model="password"
              type="password"
              placeholder="••••••••"
              class="w-full px-4 py-3 bg-gray-50 dark:bg-[#1e1e1e] border border-gray-300 dark:border-gray-600 text-gray-900 dark:text-white rounded-xl focus:ring-2 focus:ring-emerald-500 focus:border-emerald-500 outline-none transition-all placeholder-gray-400 dark:placeholder-gray-500"
              :class="{'border-red-500 focus:ring-red-500 focus:border-red-500': errors.password}"
              :disabled="isSubmitting"
          />
          <span v-if="errors.password" class="text-red-500 text-xs mt-1.5 font-medium block">{{ errors.password }}</span>
        </div>

        <button
            type="submit"
            :disabled="isSubmitting"
            class="w-full bg-emerald-600 text-white font-bold py-3.5 rounded-xl hover:bg-emerald-700 focus:ring-4 focus:ring-emerald-500/50 transition-all mt-2 disabled:opacity-70 disabled:cursor-not-allowed flex items-center justify-center gap-2 shadow-lg shadow-emerald-600/20">
          <svg v-if="isSubmitting" class="animate-spin -ml-1 mr-2 h-5 w-5 text-white" fill="none" viewBox="0 0 24 24">
            <circle class="opacity-25" cx="12" cy="12" r="10" stroke="currentColor" stroke-width="4"></circle>
            <path class="opacity-75" fill="currentColor" d="M4 12a8 8 0 018-8V0C5.373 0 0 5.373 0 12h4zm2 5.291A7.962 7.962 0 014 12H0c0 3.042 1.135 5.824 3 7.938l3-2.647z"></path>
          </svg>
          {{ isSubmitting ? 'Mengautentikasi...' : 'Login' }}
        </button>
      </form>

      <div class="mt-8 pt-6 border-t border-gray-200 dark:border-gray-800 text-center">
        <p class="text-xs text-gray-500 dark:text-gray-500 font-medium">Sistem Informasi Dilindungi Enkripsi End-to-End</p>
      </div>

    </div>
  </div>
</template>