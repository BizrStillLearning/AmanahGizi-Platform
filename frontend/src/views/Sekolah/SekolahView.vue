<script setup>
import { ref, onMounted } from 'vue'
import { useRouter } from 'vue-router'
import DashboardLayout from '../../components/layout/DashboardLayout.vue'
import api from '../../utils/api'
import Swal from 'sweetalert2'

const router = useRouter()
const aktifPengiriman = ref(null)
const isLoading = ref(false)

const rating = ref(5)
const catatan = ref('')

const handleLogout = () => {
  localStorage.clear()
  router.push('/login')
}

const fetchDataSekolah = async () => {
  try {
    const response = await api.get('/api/v1/pengiriman')
    const data = response.data.data || []
    if (data.length > 0) {
      aktifPengiriman.value = data[data.length - 1]
    }
  } catch (error) {
    console.error("Gagal memuat data sekolah:", error)
  }
}

const submitEvaluasi = async () => {
  if (!aktifPengiriman.value) return

  isLoading.value = true
  try {
    await api.post(`/api/v1/pengiriman/${aktifPengiriman.value.ID}/evaluasi`, {
      rating: parseInt(rating.value),
      catatan: catatan.value
    })

    Swal.fire('Terima Kasih', 'Evaluasi Anda berhasil dikirim ke Auditor.', 'success')
    aktifPengiriman.value.Rating = parseInt(rating.value) // Update UI lokal
  } catch (error) {
    Swal.fire('Gagal', 'Terjadi kesalahan saat mengirim evaluasi.', 'error')
  } finally {
    isLoading.value = false
  }
}

onMounted(() => {
  fetchDataSekolah()
})
</script>

<template>
  <DashboardLayout>
    <template #actions>
      <div class="flex items-center gap-3 border-l border-gray-200 dark:border-gray-700 pl-4">
        <button @click="handleLogout" class="text-sm font-medium text-red-600 hover:underline">Logout</button>
      </div>
    </template>

    <div class="max-w-md mx-auto space-y-6 pb-20">

      <div class="text-center mb-8">
        <h1 class="text-2xl font-bold text-gray-900 dark:text-white">{{ aktifPengiriman?.Sekolah?.NamaSekolah || 'Dashboard Sekolah' }}</h1>
        <p class="text-gray-500 text-sm mt-1">Penerimaan & Evaluasi Program Makan Bergizi</p>
      </div>

      <div v-if="!aktifPengiriman" class="text-center py-10">
        <p class="text-gray-500">Belum ada jadwal distribusi makanan hari ini.</p>
      </div>

      <div v-else class="space-y-6">

        <div v-if="aktifPengiriman.Status !== 'SUKSES'" class="bg-blue-600 rounded-2xl p-8 text-center text-white shadow-lg relative overflow-hidden">
          <div class="absolute -top-10 -right-10 w-32 h-32 bg-white opacity-10 rounded-full"></div>
          <h2 class="text-sm font-medium text-blue-100 uppercase tracking-widest mb-4">Kode OTP Hari Ini</h2>

          <div class="bg-white text-blue-600 font-black text-5xl tracking-[0.2em] py-6 rounded-xl shadow-inner mb-4">
            {{ aktifPengiriman.TokenRahasia }}
          </div>

          <p class="text-sm text-blue-100">Berikan kode ini kepada kurir HANYA JIKA masakan telah Anda terima secara fisik dan utuh.</p>
        </div>

        <div v-if="aktifPengiriman.Status === 'SUKSES' && aktifPengiriman.Rating === 0" class="bg-white dark:bg-[#1e1e1e] border border-gray-200 dark:border-gray-800 rounded-2xl p-6 shadow-sm">
          <div class="flex items-center gap-3 mb-6">
            <div class="w-10 h-10 bg-emerald-100 text-emerald-600 rounded-full flex items-center justify-center text-xl">✅</div>
            <div>
              <h3 class="font-bold text-gray-900 dark:text-white">Makanan Diterima</h3>
              <p class="text-xs text-gray-500">Silakan isi evaluasi siswa</p>
            </div>
          </div>

          <form @submit.prevent="submitEvaluasi" class="space-y-4">
            <div>
              <label class="block text-sm font-medium text-gray-700 dark:text-gray-300 mb-2">Rating Rasa & Kualitas</label>
              <input v-model="rating" type="range" min="1" max="5" class="w-full accent-emerald-500">
              <div class="flex justify-between text-xs text-gray-500 mt-1">
                <span>Buruk (1)</span>
                <span class="font-bold text-emerald-600">{{ rating }} Bintang</span>
                <span>Sangat Baik (5)</span>
              </div>
            </div>

            <div>
              <label class="block text-sm font-medium text-gray-700 dark:text-gray-300 mb-1">Evaluasi Sisa Makanan (Food Waste)</label>
              <textarea
                  v-model="catatan"
                  rows="3"
                  placeholder="Contoh: Siswa banyak menyisakan sayur bayam, namun ayam habis."
                  required
                  class="w-full px-4 py-3 bg-gray-50 dark:bg-[#121212] border border-gray-300 dark:border-gray-700 rounded-xl focus:ring-2 focus:ring-emerald-500 outline-none text-sm text-gray-900 dark:text-white"
              ></textarea>
            </div>

            <button
                type="submit"
                :disabled="isLoading"
                class="w-full py-3 bg-emerald-600 text-white rounded-xl font-bold shadow-md hover:bg-emerald-700 disabled:opacity-50 transition-colors"
            >
              {{ isLoading ? 'Mengirim...' : 'Kirim Laporan ke Auditor' }}
            </button>
          </form>
        </div>

        <div v-if="aktifPengiriman.Rating > 0" class="text-center py-10 bg-gray-50 dark:bg-[#121212] border border-gray-200 dark:border-gray-800 rounded-2xl">
          <span class="text-4xl block mb-2">🎉</span>
          <h3 class="font-bold text-gray-900 dark:text-white">Tugas Hari Ini Selesai</h3>
          <p class="text-sm text-gray-500 mt-1">Terima kasih atas laporan dan partisipasi Anda.</p>
        </div>

      </div>
    </div>
  </DashboardLayout>
</template>
