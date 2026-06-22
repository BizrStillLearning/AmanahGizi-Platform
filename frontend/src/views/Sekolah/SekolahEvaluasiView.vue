<script setup>
import { ref, reactive, onMounted } from 'vue'
import api from '../../utils/api'
import Swal from 'sweetalert2'

const isLoading = ref(true)
const isSubmitting = ref(false)
const activeTask = ref(null)

const form = reactive({ rating: 0, sisa: '' })
const errors = reactive({ rating: '', sisa: '' })

const fetchPengiriman = async () => {
  isLoading.value = true
  try {
    const response = await api.get('/pengiriman')
    if (response.data.data.length > 0) {
      activeTask.value = response.data.data[response.data.data.length - 1]
    }
  } catch (error) {
    console.error("Gagal memuat status:", error)
  } finally {
    isLoading.value = false
  }
}

const submitEvaluasi = async () => {
  errors.rating = ''
  errors.sisa = ''
  let valid = true

  if (form.rating === 0) { errors.rating = 'Beri rating minimal 1 bintang.'; valid = false; }
  if (!form.sisa) { errors.sisa = 'Pilih estimasi sisa makanan.'; valid = false; }

  if (valid) {
    isSubmitting.value = true
    try {
      const catatanLengkap = `Sisa makanan: ${form.sisa}`

      await api.patch(`/pengiriman/${activeTask.value.ID}/evaluasi`, {
        rating: form.rating,
        catatan: catatanLengkap
      })

      await Swal.fire({
        title: 'Terima Kasih!',
        text: 'Evaluasi gizi dan sisa makanan berhasil dikirim ke sistem.',
        icon: 'success',
        confirmButtonColor: '#059669'
      })

      fetchPengiriman()
    } catch (error) {
      Swal.fire('Gagal', 'Terjadi kesalahan saat menyimpan evaluasi.', 'error')
    } finally {
      isSubmitting.value = false
    }
  }
}

onMounted(() => {
  fetchPengiriman()
})
</script>

<template>
  <div class="max-w-3xl mx-auto space-y-6">
    <div class="bg-white dark:bg-amanah-card rounded-xl shadow-sm border border-gray-200 dark:border-gray-700 overflow-hidden transition-colors">

      <div class="bg-emerald-50 dark:bg-emerald-900/30 px-6 py-4 border-b border-emerald-100 dark:border-emerald-800">
        <h2 class="text-sm font-bold text-emerald-800 dark:text-emerald-400 uppercase tracking-wider">Form Evaluasi Konsumsi</h2>
      </div>

      <div class="p-6 md:p-8 space-y-6">

        <div v-if="isLoading" class="animate-pulse space-y-4">
          <div class="h-4 bg-gray-200 dark:bg-gray-700 rounded w-3/4"></div>
          <div class="h-10 bg-gray-200 dark:bg-gray-700 rounded w-full"></div>
        </div>

        <div v-else-if="!activeTask || activeTask.status !== 'SELESAI'" class="text-center py-8">
          <div class="text-5xl mb-4">⏳</div>
          <h3 class="text-lg font-bold text-gray-800 dark:text-gray-200">Belum Ada Pengiriman Selesai</h3>
          <p class="text-sm text-gray-500 dark:text-gray-400 mt-2">Anda baru bisa mengisi evaluasi setelah kurir tiba dan PIN diverifikasi.</p>
        </div>

        <div v-else-if="activeTask.rating > 0" class="text-center py-8">
          <div class="text-5xl mb-4">🌟</div>
          <h3 class="text-lg font-bold text-gray-800 dark:text-gray-200">Evaluasi Hari Ini Selesai</h3>
          <p class="text-sm text-gray-500 dark:text-gray-400 mt-2">Terima kasih telah melaporkan kualitas gizi hari ini.</p>
        </div>

        <form v-else @submit.prevent="submitEvaluasi" class="space-y-6">
          <p class="text-sm text-gray-500 dark:text-gray-400">Silakan isi ulasan kepuasan dan estimasi sisa makanan pasca-konsumsi anak-anak.</p>

          <div>
            <label class="block text-sm font-bold text-gray-700 dark:text-gray-300 mb-2">Tingkat Kepuasan Rasa</label>
            <div class="flex gap-4">
              <button type="button" v-for="star in 5" :key="star" @click="form.rating = star" class="focus:outline-none transition-transform hover:scale-110">
                <span class="text-4xl" :class="star <= form.rating ? 'text-amber-400' : 'text-gray-200 dark:text-gray-600'">★</span>
              </button>
            </div>
            <span v-if="errors.rating" class="text-red-500 text-xs mt-1">{{ errors.rating }}</span>
          </div>

          <div>
            <label class="block text-sm font-bold text-gray-700 dark:text-gray-300 mb-2">Persentase Sisa Makanan</label>
            <select v-model="form.sisa"
                    class="w-full bg-gray-50 dark:bg-[#1e1e1e] border rounded-lg px-4 py-3 text-gray-800 dark:text-gray-200 focus:outline-none focus:ring-2 focus:ring-emerald-500 appearance-none transition-colors"
                    :class="errors.sisa ? 'border-red-500' : 'border-gray-200 dark:border-gray-600'">
              <option value="" disabled>Pilih estimasi persentase sisa</option>
              <option value="0-5%">0% - 5% (Sangat Sedikit, Anak-anak suka)</option>
              <option value="5-15%">5% - 15% (Wajar)</option>
              <option value=">15%">> 15% (Banyak Sisa / Kurang Diminati)</option>
            </select>
            <span v-if="errors.sisa" class="text-red-500 text-xs mt-1">{{ errors.sisa }}</span>
          </div>

          <button type="submit" :disabled="isSubmitting" class="w-full bg-emerald-600 text-white font-bold py-3.5 rounded-xl shadow-lg hover:bg-emerald-700 transition-all disabled:opacity-50">
            {{ isSubmitting ? 'Mengirim Data...' : 'Kirim Evaluasi' }}
          </button>
        </form>

      </div>
    </div>
  </div>
</template>