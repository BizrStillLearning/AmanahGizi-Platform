<script setup>
import { ref, reactive, onMounted } from 'vue'
import { useRouter } from 'vue-router'
import { useAuthStore } from '../../store/auth'
import L from 'leaflet'
import 'leaflet/dist/leaflet.css'


const mapContainer = ref(null)
let map = null

const initMap = () => {
  map = L.map(mapContainer.value).setView([-7.25, 112.75], 13) // Koordinat Surabaya
  L.tileLayer('https://{s}.tile.openstreetmap.org/{z}/{x}/{y}.png').addTo(map)

  pengirimanList.value.forEach(item => {
    L.marker([item.Sekolah.latitude, item.Sekolah.longitude])
        .addTo(map)
        .bindPopup(`<b>${item.Sekolah.nama_sekolah}</b><br>Status: ${item.status}`)
  })
}

const router = useRouter()
const authStore = useAuthStore()

const isLoading = ref(true)
const pengirimanList = ref([])

const stats = reactive({
  total: 0,
  dikirim: 0,
  avgGizi: 0,
  avgRating: 0
})

const handleLogout = () => {
  authStore.logout()
  router.push('/login')
}

const fetchData = async () => {
  isLoading.value = true
  try {
    const response = await fetch('http://localhost:8080/api/v1/pengiriman', {
      headers: { 'Authorization': `Bearer ${authStore.token}` }
    })
    const data = await response.json()

    if (response.ok) {
      pengirimanList.value = data.data
      kalkulasiStatistik(data.data)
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
  <div class="min-h-screen bg-[#f8fafc] font-sans">

    <header class="bg-[#0f172a] text-white px-8 py-5 flex justify-between items-center shadow-lg">
      <div class="flex items-center gap-3">
        <div class="w-8 h-8 bg-emerald-500 rounded flex items-center justify-center font-bold text-white shadow-sm">AG</div>
        <div>
          <h1 class="text-lg font-bold leading-none">Pusat Audit Nasional</h1>
          <p class="text-xs text-slate-400 mt-1">AmanahGizi Smart Governance</p>
        </div>
      </div>
      <div class="flex items-center gap-6">
        <div class="text-right hidden md:block">
          <p class="text-sm font-bold text-slate-200">Auditor Utama</p>
          <p class="text-xs text-emerald-400">Akses Penuh</p>
        </div>
        <button @click="handleLogout" class="px-4 py-2 bg-slate-800 hover:bg-slate-700 border border-slate-700 rounded-lg text-sm font-medium transition-colors">
          Keluar Sistem
        </button>
      </div>
    </header>

    <main class="p-8 max-w-7xl mx-auto space-y-8">

      <div class="flex justify-between items-end">
        <div>
          <h2 class="text-2xl font-bold text-slate-800">Ikhtisar Distribusi Harian</h2>
          <p class="text-slate-500 text-sm mt-1">Pemantauan logistik dan evaluasi gizi secara real-time.</p>
        </div>
        <button @click="fetchData" class="flex items-center gap-2 px-4 py-2 bg-white border border-slate-200 text-slate-600 rounded-lg shadow-sm hover:bg-slate-50 font-medium text-sm transition-all">
          <svg class="w-4 h-4" :class="{'animate-spin text-emerald-600': isLoading}" fill="none" stroke="currentColor" viewBox="0 0 24 24"><path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M4 4v5h.582m15.356 2A8.001 8.001 0 004.582 9m0 0H9m11 11v-5h-.581m0 0a8.003 8.003 0 01-15.357-2m15.357 2H15"></path></svg>
          Sinkronisasi Data
        </button>
      </div>

      <div class="grid grid-cols-1 md:grid-cols-4 gap-6">
        <div class="bg-white p-6 rounded-xl border border-slate-200 shadow-sm">
          <p class="text-sm font-semibold text-slate-500 mb-2">Total Pengiriman</p>
          <p class="text-3xl font-black text-slate-800">{{ stats.total }} <span class="text-sm font-medium text-slate-400">Siklus</span></p>
        </div>
        <div class="bg-white p-6 rounded-xl border border-slate-200 shadow-sm">
          <p class="text-sm font-semibold text-slate-500 mb-2">Dalam Perjalanan</p>
          <p class="text-3xl font-black text-blue-600">{{ stats.dikirim }} <span class="text-sm font-medium text-slate-400">Aktif</span></p>
        </div>
        <div class="bg-white p-6 rounded-xl border border-slate-200 shadow-sm">
          <p class="text-sm font-semibold text-slate-500 mb-2">Rata-rata Skor Gizi</p>
          <p class="text-3xl font-black text-emerald-600">{{ stats.avgGizi }} <span class="text-sm font-medium text-slate-400">/ 100</span></p>
        </div>
        <div class="bg-white p-6 rounded-xl border border-slate-200 shadow-sm">
          <p class="text-sm font-semibold text-slate-500 mb-2">Indeks Kepuasan</p>
          <p class="text-3xl font-black text-amber-500">{{ stats.avgRating }} <span class="text-xl">★</span></p>
        </div>
      </div>

      <div class="bg-white rounded-xl border border-slate-200 shadow-sm overflow-hidden">
        <div class="bg-slate-50 px-6 py-4 border-b border-slate-200">
          <h3 class="font-bold text-slate-700">Log Pengiriman Nasional</h3>
        </div>

        <div class="overflow-x-auto">
          <table class="w-full text-left border-collapse">
            <thead>
            <tr class="text-xs font-semibold text-slate-500 uppercase tracking-wider border-b border-slate-200 bg-white">
              <th class="px-6 py-4">ID / Token</th>
              <th class="px-6 py-4">Sekolah Tujuan</th>
              <th class="px-6 py-4">Vendor & Kurir</th>
              <th class="px-6 py-4 text-center">Skor Gizi</th>
              <th class="px-6 py-4 text-center">Status</th>
              <th class="px-6 py-4">Evaluasi (Rating)</th>
            </tr>
            </thead>
            <tbody class="divide-y divide-slate-100">
            <tr v-if="isLoading">
              <td colspan="6" class="px-6 py-12 text-center text-slate-400 font-medium">Mengambil data terenkripsi dari server...</td>
            </tr>
            <tr v-else-if="pengirimanList.length === 0">
              <td colspan="6" class="px-6 py-12 text-center text-slate-400 font-medium">Belum ada data transaksi tercatat di database.</td>
            </tr>
            <tr v-else v-for="item in pengirimanList" :key="item.ID" class="hover:bg-slate-50 transition-colors">
              <td class="px-6 py-4">
                <div class="font-bold text-slate-800">#{{ item.ID }}</div>
                <div class="text-xs font-mono text-slate-400 mt-1">OTP: {{ item.token_rahasia }}</div>
              </td>
              <td class="px-6 py-4">
                <div class="font-semibold text-slate-700">{{ item.Sekolah.nama_sekolah }}</div>
                <div class="text-xs text-slate-500 line-clamp-1 mt-1">Lat: {{ item.Sekolah.latitude }}</div>
              </td>
              <td class="px-6 py-4">
                <div class="text-sm text-slate-700"><span class="text-slate-400 text-xs">V:</span> {{ item.Vendor.username }}</div>
                <div class="text-sm text-slate-700 mt-1"><span class="text-slate-400 text-xs">K:</span> {{ item.Kurir.username }}</div>
              </td>
              <td class="px-6 py-4 text-center">
                  <span class="inline-flex items-center justify-center px-2.5 py-1 rounded-md text-xs font-bold"
                        :class="item.skor_gizi_ai >= 80 ? 'bg-emerald-100 text-emerald-800' : 'bg-red-100 text-red-800'">
                    {{ item.skor_gizi_ai }}
                  </span>
              </td>
              <td class="px-6 py-4 text-center">
                  <span class="inline-flex px-3 py-1 rounded-full text-xs font-bold tracking-wide"
                        :class="{
                          'bg-amber-100 text-amber-700': item.status === 'PROSES_MASAK',
                          'bg-blue-100 text-blue-700': item.status === 'DIKIRIM',
                          'bg-emerald-100 text-emerald-700': item.status === 'SELESAI'
                        }">
                    {{ item.status }}
                  </span>
              </td>
              <td class="px-6 py-4">
                <div v-if="item.status === 'SELESAI' && item.rating > 0">
                  <div class="text-amber-400 text-sm tracking-widest">{{ '★'.repeat(item.rating) }}</div>
                  <div class="text-xs text-slate-500 mt-1 italic w-48 truncate" :title="item.catatan">
                    "{{ item.catatan || 'Tidak ada catatan' }}"
                  </div>
                </div>
                <div v-else-if="item.status === 'SELESAI'" class="text-xs text-slate-400 italic">Menunggu Evaluasi</div>
                <div v-else class="text-xs text-slate-300">-</div>
              </td>
            </tr>
            </tbody>
          </table>
        </div>
      </div>

    </main>
  </div>
</template>

