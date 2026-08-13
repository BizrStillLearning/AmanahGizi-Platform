<script setup>
import { ref } from 'vue'
import axios from 'axios'

const props = defineProps({
  pengirimanId: {
    type: Number,
    required: true
  },
  resepRencana: {
    type: String,
    default: 'Memuat resep...'
  }
})

const fileInput = ref(null)
const previewUrl = ref(null)
const isLoading = ref(false)
const responseData = ref(null)
const errorData = ref(null)

const onFileChange = (e) => {
  const file = e.target.files[0]
  if (file) {
    previewUrl.value = URL.createObjectURL(file)
  }
}

const submitAuditVisual = async () => {
  if (!fileInput.value.files[0]) return

  isLoading.value = true
  responseData.value = null
  errorData.value = null

  const formData = new FormData()
  formData.append('foto_makanan', fileInput.value.files[0])

  try {
    const API_URL = import.meta.env.VITE_API_URL
    const token = localStorage.getItem('token')

    const res = await axios.post(`${API_URL}/api/v1/pengiriman/${props.pengirimanId}/audit-gizi`, formData, {
      headers: {
        'Content-Type': 'multipart/form-data',
        Authorization: `Bearer ${token}`
      }
    })

    responseData.value = res.data
  } catch (err) {
    errorData.value = err.response?.data || { error: 'Terjadi kesalahan pada server.' }
  } finally {
    isLoading.value = false
  }
}
</script>

<template>
  <div class="bg-white dark:bg-[#1e1e1e] p-6 rounded-2xl border border-gray-200 dark:border-gray-800 shadow-sm">
    <div class="flex items-center gap-3 mb-2">
      <div class="w-10 h-10 bg-amber-100 dark:bg-amber-900/30 rounded-lg flex items-center justify-center text-xl">📸</div>
      <h2 class="text-xl font-bold text-gray-900 dark:text-gray-100">Fase 2: Audit Visual Kamera</h2>
    </div>
    <p class="text-sm text-gray-500 dark:text-gray-400 mb-6">Target Resep: <span class="font-semibold text-gray-700 dark:text-gray-300">"{{ resepRencana }}"</span></p>

    <form @submit.prevent="submitAuditVisual" class="space-y-4">
      <div class="w-full relative border-2 border-dashed border-gray-300 dark:border-gray-700 rounded-xl p-4 flex flex-col items-center justify-center min-h-[200px] hover:border-amber-500 transition-colors">

        <input
            type="file"
            ref="fileInput"
            @change="onFileChange"
            accept="image/*"
            required
            class="absolute inset-0 w-full h-full opacity-0 cursor-pointer"
        />

        <div v-if="!previewUrl" class="text-center">
          <div class="text-4xl mb-2 text-gray-400">📷</div>
          <p class="text-sm text-gray-600 dark:text-gray-400 font-medium">Klik atau seret foto masakan ke sini</p>
        </div>

        <img v-else :src="previewUrl" class="max-h-48 rounded-lg object-contain" alt="Preview" />
      </div>

      <button
          type="submit"
          :disabled="isLoading || !previewUrl"
          class="w-full py-3 bg-amber-500 text-white rounded-xl font-semibold hover:bg-amber-600 transition-colors disabled:opacity-50 flex justify-center items-center gap-2"
      >
        <span v-if="isLoading" class="animate-spin text-xl">⏳</span>
        {{ isLoading ? 'AI Sedang Membandingkan...' : 'Audit Foto Masakan' }}
      </button>
    </form>

    <div v-if="responseData" class="mt-6 p-4 rounded-xl border" :class="responseData.skor >= 75 ? 'bg-emerald-50 border-emerald-200 dark:bg-emerald-900/20 dark:border-emerald-800/50' : 'bg-red-50 border-red-200 dark:bg-red-900/20 dark:border-red-800/50'">
      <h3 class="font-bold mb-1" :class="responseData.skor >= 75 ? 'text-emerald-700 dark:text-emerald-400' : 'text-red-700 dark:text-red-400'">
        {{ responseData.skor >= 75 ? '✅ Realisasi Sesuai' : '⚠️ Gizi Tidak Sesuai Rencana' }} (Skor: {{ responseData.skor }})
      </h3>
      <p class="text-sm text-gray-700 dark:text-gray-300">{{ responseData.detail }}</p>

      <button v-if="responseData.skor < 75" class="mt-4 w-full py-2 bg-red-600 hover:bg-red-700 text-white rounded-lg text-sm font-medium transition-colors">
        Gunakan Emergency Bypass (Kirim Darurat)
      </button>
    </div>
  </div>
</template>
