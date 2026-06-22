<script setup>
import { ref, onMounted, nextTick } from 'vue'
import api from '../../utils/api'
import L from 'leaflet'
import 'leaflet/dist/leaflet.css'

const activeTask = ref(null)
const isLoading = ref(true)
let map = null

const initMap = () => {
  if (!activeTask.value || !activeTask.value.Sekolah) return

  if (map) {
    map.remove()
  }

  const sekolahLatLng = [activeTask.value.Sekolah.latitude, activeTask.value.Sekolah.longitude]

  const dapurLatLng = [sekolahLatLng[0] - 0.015, sekolahLatLng[1] - 0.015]

  map = L.map('map-lacak', { zoomControl: true }).setView(sekolahLatLng, 14)

  L.tileLayer('https://{s}.basemaps.cartocdn.com/rastertiles/voyager/{z}/{x}/{y}{r}.png', {
    maxZoom: 19,
    attribution: '&copy; CARTO'
  }).addTo(map)

  L.polyline([dapurLatLng, sekolahLatLng], { color: '#3b82f6', weight: 4, dashArray: '8, 8' }).addTo(map)

  const createMarker = (color) => L.divIcon({
    className: 'bg-transparent',
    html: `<div class="w-5 h-5 rounded-full border-2 border-white shadow-lg ${color}"></div>`,
    iconSize: [20, 20]
  })

  L.marker(dapurLatLng, { icon: createMarker('bg-yellow-500') }).addTo(map).bindTooltip('Dapur Vendor')
  L.marker(sekolahLatLng, { icon: createMarker('bg-emerald-500') }).addTo(map).bindTooltip(activeTask.value.Sekolah.nama_sekolah, { permanent: true })
}

const fetchPengiriman = async () => {
  isLoading.value = true
  try {
    const response = await api.get('/pengiriman')
    if (response.data.data.length > 0) {
      activeTask.value = response.data.data[response.data.data.length - 1]
      nextTick(() => {
        if (activeTask.value.status === 'DIKIRIM' || activeTask.value.status === 'PROSES_MASAK') {
          initMap()
        }
      })
    }
  } catch (error) {
    console.error("Gagal menarik data lacak:", error)
  } finally {
    isLoading.value = false
  }
}

onMounted(() => {
  fetchPengiriman()
})
</script>

<template>
  <div class="h-[calc(100vh-6rem)] relative rounded-xl overflow-hidden shadow-sm border border-gray-200 dark:border-gray-700">

    <div v-if="isLoading" class="absolute inset-0 bg-gray-50 dark:bg-[#121212] flex items-center justify-center z-10">
      <p class="text-gray-500 dark:text-gray-400 animate-pulse font-medium">Memuat lokasi langsung...</p>
    </div>

    <div v-else-if="!activeTask || (activeTask.status === 'SELESAI')" class="absolute inset-0 bg-gray-50 dark:bg-[#121212] flex flex-col items-center justify-center z-10 text-center p-6">
      <div class="text-5xl mb-4">🛑</div>
      <h2 class="text-xl font-bold text-gray-800 dark:text-gray-200">Tidak Ada Pengiriman Berjalan</h2>
      <p class="text-gray-500 dark:text-gray-400 mt-2">Jadwal hari ini telah diselesaikan atau belum dimulai.</p>
    </div>

    <div v-else class="h-full w-full relative z-0">
      <div id="map-lacak" class="w-full h-full z-0"></div>

      <div class="absolute top-4 left-4 right-4 z-[400] bg-white/90 dark:bg-[#1e1e1e]/90 backdrop-blur-md p-4 md:max-w-md md:left-auto md:right-4 rounded-xl shadow-lg border border-gray-100 dark:border-gray-700 transition-colors">
        <div class="flex items-center gap-4">
          <div class="w-12 h-12 bg-blue-100 dark:bg-blue-900/30 rounded-full flex items-center justify-center text-blue-600 dark:text-blue-400 shrink-0">
            <svg class="w-7 h-7" fill="none" stroke="currentColor" viewBox="0 0 24 24"><path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M16 7a4 4 0 11-8 0 4 4 0 018 0zM12 14a7 7 0 00-7 7h14a7 7 0 00-7-7z"></path></svg>
          </div>
          <div class="flex-1">
            <p class="text-xs text-gray-500 dark:text-gray-400 font-medium uppercase tracking-wider">Kurir Bertugas</p>
            <p class="text-base font-bold text-gray-800 dark:text-gray-100 truncate">
              {{ activeTask?.Kurir?.username || 'Menunggu Penugasan' }}
            </p>
          </div>
          <div class="text-right">
            <p class="text-xs text-gray-500 dark:text-gray-400 font-medium">Status</p>
            <p class="text-sm font-bold text-amber-600 dark:text-amber-400">
              {{ (activeTask?.Status || activeTask?.status || '').replace('_', ' ') || 'MEMUAT...' }}
            </p>
          </div>
        </div>
      </div>
    </div>

  </div>
</template>

