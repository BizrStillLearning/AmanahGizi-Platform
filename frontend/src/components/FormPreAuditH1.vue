<script setup>
import { ref } from 'vue'
import axios from 'axios'

const resepRencana = ref('')
const sekolahId = ref(1)
const kurirId = ref(4)
const isLoading = ref(false)
const responseData = ref(null)
const errorData = ref(null)

const submitRencana = async () => {
  isLoading.value = true
  responseData.value = null
  errorData.value = null

  try {
    const API_URL = import.meta.env.VITE_API_URL
    const token = localStorage.getItem('token')

    const res = await axios.post(`${API_URL}/api/v1/pengiriman/rencana`, {
      sekolah_id: sekolahId.value,
      kurir_id: kurirId.value,
      resep_rencana: resepRencana.value
    }, {
      headers: { Authorization: `Bearer ${token}` }
    })

    responseData.value = res.data
    resepRencana.value = ''
  } catch (err) {
    errorData.value = err.response?.data || { error: 'Terjadi kesalahan pada server.' }
  } finally {
    isLoading.value = false
  }
}
</script>

<template>
  <div class="bg-white dark:bg-[#1e1e1e] p-6 rounded-2xl border border-gray-200 dark:border-gray-800 shadow-sm">
    <div class="flex items-center gap-3 mb-4">
      <div class="w-10 h-10 bg-blue-100 dark:bg-blue-900/30 rounded-lg flex items-center justify-center text-xl">📝</div>
      <h2 class="text-xl font-bold text-gray-900 dark:text-gray-100">Fase 1: Pre-Audit Resep H-1</h2>
    </div>

    <form @submit.prevent="submitRencana" class="space-y-4">
      <div>
        <label class="block text-sm font-medium text-gray-700 dark:text-gray-300 mb-1">Rancangan Menu & Gramasi</label>
        <textarea
            v-model="resepRencana"
            rows="3"
            required
            placeholder="Contoh: Nasi Putih 100g, Ayam Goreng 80g, Tempe Balado 50g, Sayur Bayam 50g..."
            class="w-full px-4 py-3 bg-gray-50 dark:bg-[#121212] border border-gray-300 dark:border-gray-700 rounded-xl focus:ring-2 focus:ring-blue-500 focus:outline-none text-gray-900 dark:text-gray-100 transition-colors"
        ></textarea>
      </div>

      <button
          type="submit"
          :disabled="isLoading"
          class="w-full py-3 bg-blue-600 text-white rounded-xl font-semibold hover:bg-blue-700 transition-colors disabled:opacity-50 flex justify-center items-center gap-2"
      >
        <span v-if="isLoading" class="animate-spin text-xl">⏳</span>
        {{ isLoading ? 'Menganalisis Gizi AI...' : 'Kirim Rancangan Resep' }}
      </button>
    </form>

    <div v-if="responseData" class="mt-6 p-4 bg-emerald-50 dark:bg-emerald-900/20 border border-emerald-200 dark:border-emerald-800/50 rounded-xl">
      <h3 class="font-bold text-emerald-700 dark:text-emerald-400 mb-1">✅ Resep Disetujui (Skor: {{ responseData.skor }})</h3>
      <p class="text-sm text-gray-700 dark:text-gray-300">{{ responseData.detail }}</p>
    </div>

    <div v-if="errorData" class="mt-6 p-4 bg-red-50 dark:bg-red-900/20 border border-red-200 dark:border-red-800/50 rounded-xl">
      <h3 class="font-bold text-red-700 dark:text-red-400 mb-1">❌ Resep Ditolak (Skor: {{ errorData.skor }})</h3>
      <p class="text-sm text-gray-700 dark:text-gray-300">{{ errorData.error }}</p>
      <p class="text-xs text-gray-600 dark:text-gray-400 mt-2 italic">{{ errorData.detail }}</p>
    </div>
  </div>
</template>