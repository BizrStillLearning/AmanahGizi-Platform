<script setup>
import { ref, onMounted, computed, reactive } from 'vue'
import api from '../../utils/api'
import Swal from 'sweetalert2'

const isLoading = ref(true)
const isSubmitting = ref(false)
const activeTask = ref(null)

const formRating = reactive({ rating: 0, catatan: '' })

const tanggalHariIni = computed(() => {
  const options = { weekday: 'long', year: 'numeric', month: 'long', day: 'numeric' }
  return new Date().toLocaleDateString('id-ID', options)
})

const fetchPengiriman = async () => {
  isLoading.value = true
  try {
    const response = await api.get('/pengiriman')
    if (response.data.data.length > 0) {
      activeTask.value = response.data.data[response.data.data.length - 1]
    }
  } catch (error) {
    console.error("Gagal memuat status pengiriman:", error)
  } finally {
    isLoading.value = false
  }
}

const submitEvaluasi = async () => {
  if (formRating.rating === 0) return
  isSubmitting.value = true

  try {
    await api.patch(`/pengiriman/${activeTask.value.ID}/evaluasi`, {
      rating: formRating.rating,
      catatan: formRating.catatan
    })

    await Swal.fire({
      title: 'Terima Kasih!',
      text: 'Evaluasi kualitas makanan berhasil dikirim.',
      icon: 'success',
      confirmButtonColor: '#059669'
    })

    fetchPengiriman()
  } catch (error) {
    console.error("Error rating:", error)
    Swal.fire('Gagal', 'Terjadi kesalahan jaringan.', 'error')
  } finally {
    isSubmitting.value = false
  }
}

onMounted(() => {
  fetchPengiriman()
})

const navClass =
    "px-4 py-2 rounded-full text-sm font-medium transition-all duration-200"

const activeClass =
    "bg-green-600 text-white shadow-md shadow-emerald-600/20"
</script>

<template>
  <div class="max-w-4xl mx-auto space-y-6">

    <div class="flex justify-between items-end bg-white dark:bg-amanah-card p-6 rounded-xl border border-gray-200 dark:border-gray-700 shadow-sm transition-colors">
      <div>
        <h1 class="text-2xl font-bold text-gray-800 dark:text-gray-100">Status Pengiriman Hari Ini</h1>
        <p class="text-sm text-gray-500 dark:text-gray-400 mt-1">{{ tanggalHariIni }}</p>
      </div>
      <button @click="fetchPengiriman" class="flex items-center gap-2 px-4 py-2 bg-gray-50 dark:bg-gray-800 border border-gray-200 dark:border-gray-600 text-gray-600 dark:text-gray-300 rounded-lg shadow-sm hover:bg-gray-100 dark:hover:bg-gray-700 font-medium text-sm transition-all">
        <svg class="w-4 h-4" :class="{'animate-spin text-blue-600': isLoading}" fill="none" stroke="currentColor" viewBox="0 0 24 24"><path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M4 4v5h.582m15.356 2A8.001 8.001 0 004.582 9m0 0H9m11 11v-5h-.581m0 0a8.003 8.003 0 01-15.357-2m15.357 2H15"></path></svg>
        Segarkan
      </button>
    </div>

    <div v-if="isLoading" class="bg-white dark:bg-amanah-card rounded-xl shadow-sm border border-gray-200 dark:border-gray-700 p-10 space-y-4 animate-pulse">
      <div class="h-16 bg-gray-200 dark:bg-gray-700 rounded-full w-16 mx-auto"></div>
      <div class="h-6 bg-gray-200 dark:bg-gray-700 rounded w-1/3 mx-auto"></div>
      <div class="h-4 bg-gray-200 dark:bg-gray-700 rounded w-1/2 mx-auto"></div>
    </div>

    <div v-else-if="!activeTask" class="bg-white dark:bg-amanah-card p-12 rounded-xl border border-gray-200 dark:border-gray-700 text-center shadow-sm transition-colors">
      <div class="text-6xl mb-6">🍽️</div>
      <h2 class="text-xl font-bold text-gray-700 dark:text-gray-200">Belum Ada Jadwal</h2>
      <p class="text-gray-500 dark:text-gray-400 mt-2">Jadwal distribusi makan siang belum dibuat oleh Vendor hari ini.</p>
    </div>

    <div v-else class="space-y-6">

      <div v-if="activeTask.status === 'PROSES_MASAK'" class="bg-white dark:bg-[#1e1e1e] rounded-xl shadow-sm border border-yellow-300 dark:border-yellow-700 p-10 text-center transition-colors">
        <div class="inline-block p-4 bg-yellow-50 dark:bg-yellow-900/30 rounded-full mb-4 text-4xl">👨‍🍳</div>
        <h2 class="text-xl font-bold text-gray-800 dark:text-gray-100">Makanan Sedang Disiapkan</h2>
        <p class="text-gray-500 dark:text-gray-400 mt-2">Dapur umum sedang memproses masakan. Tunggu hingga status berubah menjadi dikirim.</p>
      </div>

      <div v-else-if="activeTask.status === 'DIKIRIM'" class="bg-white dark:bg-amanah-card rounded-xl shadow-xl border-2 border-blue-500 dark:border-blue-600 overflow-hidden transition-colors">
        <div class="bg-blue-600 dark:bg-blue-700 p-6 text-center text-white">
          <span class="text-xs font-bold bg-blue-800/50 px-3 py-1 rounded-full uppercase tracking-widest">Kurir Menuju Sekolah</span>
          <h2 class="text-xl font-bold mt-4">Berikan PIN ini kepada Kurir</h2>
        </div>
        <div class="p-12 text-center bg-blue-50 dark:bg-[#1a2332]">
          <div class="text-7xl font-black tracking-[0.25em] text-blue-700 dark:text-blue-400 font-mono select-all">
            {{ activeTask.token_rahasia }}
          </div>
          <p class="text-sm text-blue-600 dark:text-blue-300 mt-6 font-medium max-w-md mx-auto">
            Kurir membutuhkan 6-digit PIN ini untuk membuka segel cerdas (Smart Lock) dan mengonfirmasi penyelesaian tugas di aplikasi mereka.
          </p>
        </div>
      </div>

      <div v-else-if="activeTask.status === 'SELESAI' && activeTask.rating === 0" class="bg-white dark:bg-amanah-card rounded-xl shadow-sm border border-emerald-200 dark:border-emerald-800 overflow-hidden transition-colors">
        <div class="bg-emerald-50 dark:bg-emerald-900/20 p-6 border-b border-emerald-100 dark:border-emerald-800 text-center">
          <div class="text-5xl mb-4">✅</div>
          <h2 class="text-xl font-bold text-emerald-800 dark:text-emerald-400">Distribusi Selesai!</h2>
          <p class="text-sm text-emerald-600 dark:text-emerald-500 mt-1">Mohon berikan evaluasi kualitas makanan hari ini agar Vendor dapat dibayar.</p>
        </div>
        <div class="p-8 max-w-xl mx-auto space-y-6">
          <div>
            <label class="block text-sm font-bold text-gray-700 dark:text-gray-300 text-center mb-4">Rating Makanan</label>
            <div class="flex justify-center gap-4">
              <button v-for="star in 5" :key="star" @click="formRating.rating = star" class="text-5xl focus:outline-none transition-transform hover:scale-110">
                <span :class="star <= formRating.rating ? 'text-amber-400' : 'text-gray-300 dark:text-gray-600'">★</span>
              </button>
            </div>
          </div>
          <div>
            <label class="block text-sm font-bold text-gray-700 dark:text-gray-300 mb-2">Catatan Tambahan (Opsional)</label>
            <textarea v-model="formRating.catatan" rows="4" placeholder="Contoh: Makanan masih hangat, namun sisa nasi cukup banyak..." class="w-full px-4 py-3 text-sm border border-gray-300 dark:border-gray-600 bg-white dark:bg-[#1e1e1e] text-gray-800 dark:text-gray-200 rounded-lg focus:ring-2 focus:ring-emerald-500 outline-none resize-none transition-colors"></textarea>
          </div>
          <button @click="submitEvaluasi" :disabled="formRating.rating === 0 || isSubmitting" class="w-full py-4 rounded-lg font-bold transition-all text-lg" :class="formRating.rating === 0 || isSubmitting ? 'bg-gray-200 dark:bg-gray-700 text-gray-400 dark:text-gray-500 cursor-not-allowed' : 'bg-emerald-600 text-white shadow-lg hover:bg-emerald-700'">
            {{ isSubmitting ? 'Menyimpan ke Blockchain...' : 'Kirim Evaluasi Gizi' }}
          </button>
        </div>
      </div>

      <div v-else-if="activeTask.status === 'SELESAI' && activeTask.rating > 0" class="bg-white dark:bg-amanah-card rounded-xl shadow-sm border border-gray-200 dark:border-gray-700 p-10 text-center transition-colors">
        <div class="text-5xl mb-4">🌟</div>
        <h2 class="text-xl font-bold text-gray-800 dark:text-gray-100">Evaluasi Tercatat, Terima Kasih!</h2>
        <p class="text-gray-500 dark:text-gray-400 mt-2 mb-6">Penilaian Anda sangat membantu Pemerintah untuk menjaga akuntabilitas dan kualitas gizi siswa.</p>
        <div class="inline-flex gap-2 text-amber-400 text-3xl">
          <span v-for="n in activeTask.rating" :key="n">★</span>
        </div>
      </div>

    </div>
  </div>
</template>