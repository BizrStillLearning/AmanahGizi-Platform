<script setup>
import { ref, reactive, onMounted } from 'vue'
import api from '../../utils/api'

const isLoading = ref(true)
const pengirimanList = ref([])

const stats = reactive({
  total: 0,
  dikirim: 0,
  avgGizi: 0,
  avgRating: 0
})

const fetchData = async () => {
  isLoading.value = true
  try {
    const response = await api.get('/pengiriman')
    if (response.data.data) {
      pengirimanList.value = response.data.data
      kalkulasiStatistik(response.data.data)
    }
  } catch (error) {
    console.error("Gagal load data audit:", error)
  } finally {
    isLoading.value = false
  }
}

const kalkulasiStatistik = (data) => {
  if (!data || data.length === 0) return

  stats.total = data.length
  stats.dikirim = data.filter(d => d.status === 'DIKIRIM').length

  const totalGizi = data.reduce((acc, curr) => acc + (curr.skor_gizi_ai || 0), 0)
  stats.avgGizi = Math.round(totalGizi / data.length)

  const ratedItems = data.filter(d => d.rating > 0)
  if (ratedItems.length > 0) {
    const totalRating = ratedItems.reduce((acc, curr) => acc + curr.rating, 0)
    stats.avgRating = (totalRating / ratedItems.length).toFixed(1)
  } else {
    stats.avgRating = 0
  }
}

onMounted(() => {
  fetchData()
})
</script>

<template>
  <div class="space-y-8">

    <div class="flex justify-between items-end">
      <div>
        <h2 class="text-2xl font-bold text-gray-800 dark:text-gray-100">Ikhtisar Distribusi Nasional</h2>
        <p class="text-gray-500 dark:text-gray-400 text-sm mt-1">Pemantauan logistik dan evaluasi gizi secara real-time.</p>
      </div>
      <button @click="fetchData" class="flex items-center gap-2 px-4 py-2 bg-white dark:bg-amanah-card border border-gray-200 dark:border-gray-700 text-gray-600 dark:text-gray-300 rounded-lg shadow-sm hover:bg-gray-50 dark:hover:bg-gray-800 font-medium text-sm transition-all">
        <svg class="w-4 h-4" :class="{'animate-spin text-emerald-600': isLoading}" fill="none" stroke="currentColor" viewBox="0 0 24 24"><path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M4 4v5h.582m15.356 2A8.001 8.001 0 004.582 9m0 0H9m11 11v-5h-.581m0 0a8.003 8.003 0 01-15.357-2m15.357 2H15"></path></svg>
        Sinkronisasi Data
      </button>
    </div>

    <div class="grid grid-cols-1 md:grid-cols-4 gap-6">
      <div class="bg-white dark:bg-amanah-card p-6 rounded-xl border border-gray-200 dark:border-gray-700 shadow-sm transition-colors">
        <p class="text-sm font-semibold text-gray-500 dark:text-gray-400 mb-2">Total Siklus Pengiriman</p>
        <p class="text-3xl font-black text-gray-800 dark:text-white">{{ stats.total }} <span class="text-sm font-medium text-gray-400">Siklus</span></p>
      </div>
      <div class="bg-white dark:bg-amanah-card p-6 rounded-xl border border-gray-200 dark:border-gray-700 shadow-sm transition-colors">
        <p class="text-sm font-semibold text-gray-500 dark:text-gray-400 mb-2">Kurir Dalam Perjalanan</p>
        <p class="text-3xl font-black text-blue-600 dark:text-blue-400">{{ stats.dikirim }} <span class="text-sm font-medium text-gray-400">Aktif</span></p>
      </div>
      <div class="bg-white dark:bg-amanah-card p-6 rounded-xl border border-gray-200 dark:border-gray-700 shadow-sm transition-colors">
        <p class="text-sm font-semibold text-gray-500 dark:text-gray-400 mb-2">Rata-rata Skor Gizi AI</p>
        <p class="text-3xl font-black text-emerald-600 dark:text-emerald-400">{{ stats.avgGizi }} <span class="text-sm font-medium text-gray-400">/ 100</span></p>
      </div>
      <div class="bg-white dark:bg-amanah-card p-6 rounded-xl border border-gray-200 dark:border-gray-700 shadow-sm transition-colors">
        <p class="text-sm font-semibold text-gray-500 dark:text-gray-400 mb-2">Indeks Kepuasan Sekolah</p>
        <p class="text-3xl font-black text-amber-500">{{ stats.avgRating }} <span class="text-xl">★</span></p>
      </div>
    </div>

    <div class="bg-white dark:bg-amanah-card rounded-xl border border-gray-200 dark:border-gray-700 shadow-sm overflow-hidden transition-colors">
      <div class="bg-gray-50 dark:bg-gray-800/50 px-6 py-4 border-b border-gray-200 dark:border-gray-700">
        <h3 class="font-bold text-gray-700 dark:text-gray-200">Log Pengiriman Nasional</h3>
      </div>

      <div class="overflow-x-auto">
        <table class="w-full text-left border-collapse">
          <thead>
          <tr class="text-xs font-semibold text-gray-500 dark:text-gray-400 uppercase tracking-wider border-b border-gray-200 dark:border-gray-700">
            <th class="px-6 py-4">ID / Token</th>
            <th class="px-6 py-4">Sekolah Tujuan</th>
            <th class="px-6 py-4">Vendor & Kurir</th>
            <th class="px-6 py-4 text-center">Skor Gizi</th>
            <th class="px-6 py-4 text-center">Status</th>
            <th class="px-6 py-4">Evaluasi (Rating)</th>
          </tr>
          </thead>
          <tbody class="divide-y divide-gray-100 dark:divide-gray-800">
          <tr v-if="isLoading">
            <td colspan="6" class="px-6 py-12 text-center text-gray-400 dark:text-gray-500 font-medium">Mengambil data terenkripsi dari server...</td>
          </tr>
          <tr v-else-if="pengirimanList.length === 0">
            <td colspan="6" class="px-6 py-12 text-center text-gray-400 dark:text-gray-500 font-medium">Belum ada data transaksi tercatat di database.</td>
          </tr>
          <tr v-else v-for="item in pengirimanList" :key="item.ID" class="hover:bg-gray-50 dark:hover:bg-gray-800/30 transition-colors">
            <td class="px-6 py-4">
              <div class="font-bold text-gray-800 dark:text-gray-200">#{{ item.ID }}</div>
              <div class="text-xs font-mono text-gray-400 dark:text-gray-500 mt-1">OTP: {{ item.token_rahasia }}</div>
            </td>
            <td class="px-6 py-4">
              <div class="font-semibold text-gray-700 dark:text-gray-300">{{ item.Sekolah?.nama_sekolah }}</div>
              <div class="text-xs text-gray-500 line-clamp-1 mt-1">Lat: {{ item.Sekolah?.latitude }}</div>
            </td>
            <td class="px-6 py-4">
              <div class="text-sm text-gray-700 dark:text-gray-300"><span class="text-gray-400 text-xs">V:</span> {{ item.Vendor?.username }}</div>
              <div class="text-sm text-gray-700 dark:text-gray-300 mt-1"><span class="text-gray-400 text-xs">K:</span> {{ item.Kurir?.username }}</div>
            </td>
            <td class="px-6 py-4 text-center">
                <span class="inline-flex items-center justify-center px-2.5 py-1 rounded-md text-xs font-bold"
                      :class="item.skor_gizi_ai >= 80 ? 'bg-emerald-100 text-emerald-800 dark:bg-emerald-900/30 dark:text-emerald-400' : 'bg-red-100 text-red-800 dark:bg-red-900/30 dark:text-red-400'">
                  {{ item.skor_gizi_ai }}
                </span>
            </td>
            <td class="px-6 py-4 text-center">
                <span class="inline-flex px-3 py-1 rounded-full text-[10px] font-bold tracking-wide uppercase"
                      :class="{
                        'bg-amber-100 text-amber-700 dark:bg-amber-900/30 dark:text-amber-400': item.status === 'PROSES_MASAK',
                        'bg-blue-100 text-blue-700 dark:bg-blue-900/30 dark:text-blue-400': item.status === 'DIKIRIM',
                        'bg-emerald-100 text-emerald-700 dark:bg-emerald-900/30 dark:text-emerald-400': item.status === 'SELESAI'
                      }">
                  {{ item.status }}
                </span>
            </td>
            <td class="px-6 py-4">
              <div v-if="item.status === 'SELESAI' && item.rating > 0">
                <div class="text-amber-400 text-sm tracking-widest">{{ '★'.repeat(item.rating) }}</div>
                <div class="text-xs text-gray-500 dark:text-gray-400 mt-1 italic w-48 truncate" :title="item.catatan">
                  "{{ item.catatan || 'Tidak ada catatan' }}"
                </div>
              </div>
              <div v-else-if="item.status === 'SELESAI'" class="text-xs text-gray-400 dark:text-gray-500 italic">Menunggu Evaluasi</div>
              <div v-else class="text-xs text-gray-300 dark:text-gray-600">-</div>
            </td>
          </tr>
          </tbody>
        </table>
      </div>
    </div>

  </div>
</template>