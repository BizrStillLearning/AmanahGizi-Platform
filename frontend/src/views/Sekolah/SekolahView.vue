<script setup>
import { ref, onMounted, computed, reactive } from 'vue'
import { useRouter } from 'vue-router'
import { useAuthStore } from '../../store/auth'

const router = useRouter()
const authStore = useAuthStore()

const isLoading = ref(true)
const isSubmitting = ref(false)
const activeTask = ref(null)

const formRating = reactive({
  rating: 0,
  catatan: ''
})

const tanggalHariIni = computed(() => {
  const options = { weekday: 'long', year: 'numeric', month: 'long', day: 'numeric' }
  return new Date().toLocaleDateString('id-ID', options)
})

const handleLogout = () => {
  authStore.logout()
  router.push('/login')
}

const fetchPengiriman = async () => {
  isLoading.value = true
  try {
    const response = await fetch('http://localhost:8080/api/v1/pengiriman', {
      headers: { 'Authorization': `Bearer ${authStore.token}` }
    })
    const data = await response.json()
    if (response.ok && data.data.length > 0) {
      activeTask.value = data.data[data.data.length - 1]
    }
  } catch (error) {
    console.error("Gagal memuat logistik:", error)
  } finally {
    isLoading.value = false
  }
}

const submitEvaluasi = async () => {
  if (formRating.rating === 0) return
  isSubmitting.value = true

  try {
    const response = await fetch(`http://localhost:8080/api/v1/pengiriman/${activeTask.value.ID}/evaluasi`, {
      method: 'PATCH',
      headers: {
        'Content-Type': 'application/json',
        'Authorization': `Bearer ${authStore.token}`
      },
      body: JSON.stringify({
        rating: formRating.rating,
        catatan: formRating.catatan
      })
    })

    if (response.ok) {
      alert("Evaluasi berhasil disimpan!")
      fetchPengiriman()
    } else {
      const errData = await response.json()
      alert("Gagal: " + errData.error)
    }
  } catch (error) {
    console.error("Error rating:", error)
  } finally {
    isSubmitting.value = false
  }
}

onMounted(() => {
  fetchPengiriman()
})
</script>

<template>
  <div class="min-h-screen bg-gray-50 flex flex-col max-w-[420px] mx-auto shadow-2xl font-sans relative">

    <header class="bg-blue-600 px-5 py-4 flex justify-between items-center shadow-md">
      <div class="flex items-center gap-2 text-white">
        <div class="w-7 h-7 bg-white rounded-md flex items-center justify-center text-blue-600 text-xs font-bold">AG</div>
        <span class="font-bold tracking-wide">Penerimaan</span>
      </div>
      <button @click="handleLogout" class="p-1 hover:text-blue-200 transition-colors text-white">
        <svg class="w-5 h-5" fill="none" stroke="currentColor" viewBox="0 0 24 24"><path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M17 16l4-4m0 0l-4-4m4 4H7m6 4v1a3 3 0 01-3 3H6a3 3 0 01-3-3V7a3 3 0 013-3h4a3 3 0 013 3v1"></path></svg>
      </button>
    </header>

    <main class="flex-1 p-5 overflow-y-auto pb-20">

      <div class="flex justify-between items-end mb-4">
        <div>
          <h1 class="text-xl font-bold text-gray-800">Status Hari Ini</h1>
          <p class="text-sm text-gray-500">{{ tanggalHariIni }}</p>
        </div>
        <button @click="fetchPengiriman" class="text-blue-600 flex items-center gap-1 text-xs font-semibold hover:text-blue-800">
          <svg class="w-4 h-4" :class="{'animate-spin': isLoading}" fill="none" stroke="currentColor" viewBox="0 0 24 24"><path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M4 4v5h.582m15.356 2A8.001 8.001 0 004.582 9m0 0H9m11 11v-5h-.581m0 0a8.003 8.003 0 01-15.357-2m15.357 2H15"></path></svg>
          Refresh
        </button>
      </div>

      <div v-if="isLoading" class="text-center py-10 text-gray-400">Memuat data logistik...</div>

      <div v-else-if="!activeTask" class="bg-white p-8 rounded-xl border border-gray-200 text-center shadow-sm">
        <div class="text-4xl mb-4">🍽️</div>
        <h2 class="text-lg font-bold text-gray-700">Belum Ada Jadwal</h2>
        <p class="text-gray-500 text-sm">Jadwal distribusi makan siang belum dibuat oleh Vendor.</p>
      </div>

      <div v-else class="space-y-5">

        <div v-if="activeTask.status === 'PROSES_MASAK'" class="bg-white rounded-xl shadow-sm border border-yellow-200 p-6 text-center">
          <div class="inline-block p-3 bg-yellow-50 rounded-full mb-3 text-2xl">👨‍🍳</div>
          <h2 class="text-lg font-bold text-gray-800">Makanan Sedang Disiapkan</h2>
          <p class="text-sm text-gray-500 mt-2">Dapur umum sedang memproses masakan. Tunggu hingga status berubah menjadi dikirim.</p>
        </div>

        <div v-else-if="activeTask.status === 'DIKIRIM'" class="bg-white rounded-xl shadow-sm border-2 border-blue-500 overflow-hidden">
          <div class="bg-blue-600 p-4 text-center text-white">
            <span class="text-xs font-bold bg-blue-800 px-2 py-1 rounded-full uppercase tracking-wider">Kurir Menuju Sekolah</span>
            <h2 class="text-lg font-semibold mt-3">Berikan PIN ini kepada Kurir</h2>
          </div>
          <div class="p-8 text-center bg-blue-50">
            <div class="text-5xl font-black tracking-[0.25em] text-blue-700 font-mono select-all">
              {{ activeTask.token_rahasia }}
            </div>
            <p class="text-xs text-blue-600 mt-4 font-medium max-w-[250px] mx-auto">
              Kurir membutuhkan 6-digit PIN ini untuk membuka segel dan mengonfirmasi penyelesaian tugas.
            </p>
          </div>
        </div>

        <div v-else-if="activeTask.status === 'SELESAI' && activeTask.rating === 0" class="bg-white rounded-xl shadow-sm border border-emerald-200 overflow-hidden">
          <div class="bg-emerald-50 p-4 border-b border-emerald-100 text-center">
            <div class="text-3xl mb-2">✅</div>
            <h2 class="text-lg font-bold text-emerald-800">Distribusi Selesai!</h2>
            <p class="text-xs text-emerald-600">Mohon berikan evaluasi kualitas makanan hari ini.</p>
          </div>
          <div class="p-5 space-y-4">
            <div>
              <label class="block text-sm font-bold text-gray-700 text-center mb-2">Rating Makanan</label>
              <div class="flex justify-center gap-2">
                <button v-for="star in 5" :key="star" @click="formRating.rating = star" class="text-4xl focus:outline-none transition-transform hover:scale-110">
                  <span :class="star <= formRating.rating ? 'text-amber-400' : 'text-gray-200'">★</span>
                </button>
              </div>
            </div>
            <div>
              <label class="block text-sm font-bold text-gray-700 mb-1">Catatan Tambahan (Opsional)</label>
              <textarea v-model="formRating.catatan" rows="3" placeholder="Contoh: Makanan masih hangat, namun sisa nasi cukup banyak karena porsi terlalu besar." class="w-full px-3 py-2 text-sm border border-gray-300 rounded-lg focus:ring-2 focus:ring-emerald-500 outline-none resize-none"></textarea>
            </div>
            <button @click="submitEvaluasi" :disabled="formRating.rating === 0 || isSubmitting" class="w-full py-3 rounded-lg font-bold transition-all" :class="formRating.rating === 0 || isSubmitting ? 'bg-gray-200 text-gray-400' : 'bg-emerald-600 text-white shadow-lg hover:bg-emerald-700'">
              {{ isSubmitting ? 'Menyimpan...' : 'Kirim Evaluasi' }}
            </button>
          </div>
        </div>

        <div v-else-if="activeTask.status === 'SELESAI' && activeTask.rating > 0" class="bg-white rounded-xl shadow-sm border border-gray-200 p-6 text-center">
          <div class="text-4xl mb-3">🌟</div>
          <h2 class="text-lg font-bold text-gray-800">Terima Kasih!</h2>
          <p class="text-sm text-gray-500 mb-4">Evaluasi Anda sangat membantu untuk menjaga akuntabilitas dan kualitas gizi siswa.</p>
          <div class="inline-flex gap-1 text-amber-400 text-xl">
            <span v-for="n in activeTask.rating" :key="n">★</span>
          </div>
        </div>

      </div>
    </main>
  </div>
</template>