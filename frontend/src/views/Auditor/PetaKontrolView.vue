<script setup>
import { onMounted, reactive, ref } from 'vue'
import L from 'leaflet'
import 'leaflet/dist/leaflet.css'

const dataSekolah = ref([])
const stats = reactive({ sukses: 0, jalan: 0, kendala: 0, masak: 0 })

let map = null

const calculateStats = () => {
  stats.sukses = dataSekolah.value.filter(s => s.status === 'SUKSES').length
  stats.jalan = dataSekolah.value.filter(s => s.status === 'DI_JALAN').length
  stats.kendala = dataSekolah.value.filter(s => s.status === 'KENDALA').length
  stats.masak = dataSekolah.value.filter(s => s.status === 'PROSES_MASAK').length
}

const renderMarkers = () => {
  dataSekolah.value.forEach(sekolah => {
    let bgColor = ''
    let pulse = ''

    if (sekolah.status === 'SUKSES') bgColor = 'bg-emerald-500'
    else if (sekolah.status === 'DI_JALAN') bgColor = 'bg-amber-400'
    else if (sekolah.status === 'PROSES_MASAK') bgColor = 'bg-blue-500'
    else if (sekolah.status === 'KENDALA') {
      bgColor = 'bg-red-500'
      pulse = 'animate-ping'
    }

    const customIcon = L.divIcon({
      className: 'bg-transparent',
      html: `
        <div class="relative flex h-5 w-5">
          ${pulse ? `<span class="animate-ping absolute inline-flex h-full w-full rounded-full ${bgColor} opacity-75"></span>` : ''}
          <span class="relative inline-flex rounded-full h-5 w-5 border-2 border-white dark:border-[#2a2a2a] ${bgColor} shadow-lg shadow-black/50"></span>
        </div>
      `,
      iconSize: [20, 20],
      iconAnchor: [10, 10]
    })

    L.marker([sekolah.lat, sekolah.lng], { icon: customIcon })
        .addTo(map)
        .bindTooltip(`<b>${sekolah.nama}</b><br>Status: ${sekolah.status.replace('_', ' ')}`, {
          direction: 'top',
          offset: [0, -10],
          className: 'text-sm font-sans'
        })
  })
}

const fetchMapData = async () => {
  try {
    const response = await fetch('http://localhost:8080/api/v1/peta-kontrol')
    const result = await response.json()

    if (result.data) {
      dataSekolah.value = result.data
      calculateStats()
      renderMarkers()
    }
  } catch (error) {
    console.error('Gagal menarik data spasial peta:', error)
  }
}

onMounted(() => {
  map = L.map('map').setView([-7.280, 112.750], 13)

  L.tileLayer('https://{s}.basemaps.cartocdn.com/dark_all/{z}/{x}/{y}{r}.png', {
    attribution: '&copy; OpenStreetMap contributors & CARTO',
    subdomains: 'abcd',
    maxZoom: 19
  }).addTo(map)

  fetchMapData()
})
</script>

<template>
  <div class="space-y-6 max-w-5xl mx-auto">

    <div class="bg-white dark:bg-amanah-card rounded-xl border border-gray-200 dark:border-gray-700 shadow-sm overflow-hidden p-6 transition-colors">

      <div class="flex justify-between items-center mb-6">
        <h2 class="text-lg font-semibold text-gray-800 dark:text-gray-100 tracking-wide uppercase">Peta Sebaran Sekolah - Kota Surabaya</h2>
        <div class="flex flex-wrap gap-4 text-xs font-medium text-gray-600 dark:text-gray-300">
          <span class="flex items-center gap-2"><span class="w-3 h-3 rounded-full bg-emerald-500"></span> OTP Sukses</span>
          <span class="flex items-center gap-2"><span class="w-3 h-3 rounded-full bg-amber-400"></span> Di Jalan</span>
          <span class="flex items-center gap-2"><span class="w-3 h-3 rounded-full bg-blue-500"></span> Masih Masak</span>
          <span class="flex items-center gap-2"><span class="w-3 h-3 rounded-full bg-red-500 animate-pulse"></span> Terkendala</span>
        </div>
      </div>

      <div id="map" class="w-full h-[450px] rounded-lg border border-gray-200 dark:border-gray-700 z-0 relative overflow-hidden shadow-inner"></div>

      <div class="grid grid-cols-2 md:grid-cols-4 gap-4 mt-6">
        <div class="bg-gray-50 dark:bg-[#1e1e1e] border border-emerald-100 dark:border-gray-700 rounded-lg p-4 text-center transition-colors">
          <p class="text-gray-500 dark:text-gray-400 text-xs font-medium uppercase mb-1">Sukses (Selesai)</p>
          <p class="text-3xl font-bold text-emerald-600 dark:text-emerald-400">{{ stats.sukses }}</p>
        </div>
        <div class="bg-gray-50 dark:bg-[#1e1e1e] border border-amber-100 dark:border-gray-700 rounded-lg p-4 text-center transition-colors">
          <p class="text-gray-500 dark:text-gray-400 text-xs font-medium uppercase mb-1">Di Jalan (Dikirim)</p>
          <p class="text-3xl font-bold text-amber-500 dark:text-amber-400">{{ stats.jalan }}</p>
        </div>
        <div class="bg-gray-50 dark:bg-[#1e1e1e] border border-blue-100 dark:border-gray-700 rounded-lg p-4 text-center transition-colors">
          <p class="text-gray-500 dark:text-gray-400 text-xs font-medium uppercase mb-1">Dapur (Masak)</p>
          <p class="text-3xl font-bold text-blue-600 dark:text-blue-400">{{ stats.masak }}</p>
        </div>
        <div class="bg-red-50 dark:bg-red-900/20 border border-red-200 dark:border-red-800/50 rounded-lg p-4 text-center transition-colors">
          <p class="text-red-600 dark:text-red-400 text-xs font-medium uppercase mb-1">Terkendala (SOS)</p>
          <p class="text-3xl font-bold text-red-600 dark:text-red-500 animate-pulse">{{ stats.kendala }}</p>
        </div>
      </div>

    </div>

  </div>
</template>

<style scoped>
#map {
  z-index: 10;
}
</style>

