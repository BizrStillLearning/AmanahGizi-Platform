<script setup>
import { onMounted } from 'vue'
import { useRouter } from 'vue-router'
import L from 'leaflet'
import 'leaflet/dist/leaflet.css'

const router = useRouter()

const dataSekolah = [
  { nama: 'SDN 1 Surabaya', lat: -7.265, lng: 112.750, status: 'sukses' }, // Hijau
  { nama: 'SDN Ketabang', lat: -7.260, lng: 112.745, status: 'jalan' }, // Kuning
  { nama: 'SDN Gubeng', lat: -7.275, lng: 112.755, status: 'kendala' }, // Merah
  { nama: 'SDN Rungkut', lat: -7.310, lng: 112.780, status: 'sukses' }
]

onMounted(() => {
  const map = L.map('map').setView([-7.250445, 112.768845], 13)

  L.tileLayer('https://{s}.basemaps.cartocdn.com/dark_all/{z}/{x}/{y}{r}.png', {
    attribution: '&copy; OpenStreetMap contributors & CARTO',
    subdomains: 'abcd',
    maxZoom: 19
  }).addTo(map)

  dataSekolah.forEach(sekolah => {
    let bgColor = ''
    let pulse = ''

    if (sekolah.status === 'sukses') bgColor = 'bg-emerald-500'
    else if (sekolah.status === 'jalan') bgColor = 'bg-amber-400'
    else if (sekolah.status === 'kendala') {
      bgColor = 'bg-red-500'
      pulse = 'animate-ping'
    }

    const customIcon = L.divIcon({
      className: 'bg-transparent',
      html: `
        <div class="relative flex h-6 w-6">
          ${pulse ? `<span class="animate-ping absolute inline-flex h-full w-full rounded-full ${bgColor} opacity-75"></span>` : ''}
          <span class="relative inline-flex rounded-full h-6 w-6 border-2 border-white ${bgColor} shadow-lg"></span>
        </div>
      `,
      iconSize: [24, 24],
      iconAnchor: [12, 12]
    })

    L.marker([sekolah.lat, sekolah.lng], { icon: customIcon })
        .addTo(map)
        .bindTooltip(`<b>${sekolah.nama}</b><br>Status: ${sekolah.status.toUpperCase()}`, {
          direction: 'top',
          offset: [0, -10]
        })
  })
})
</script>

<template>
  <div class="min-h-screen bg-[#1e1e1e] text-gray-200 font-sans">

    <nav class="bg-blue-600 px-6 py-3 flex justify-between items-center shadow-md">
      <div class="flex items-center gap-6">
        <span class="text-lg font-bold text-white flex items-center gap-2">
          <div class="w-6 h-6 bg-white rounded flex items-center justify-center text-blue-600 text-xs">AG</div>
          AmanahGizi
        </span>
        <div class="flex gap-4 text-sm font-medium text-blue-100">
          <button @click="router.push('/auditor')" class="hover:text-white transition">Dashboard</button>
          <button class="text-white border-b-2 border-white pb-1">Peta Kontrol</button>
          <button @click="router.push('/auditor/audit')" class="hover:text-white transition">Audit Keuangan</button>
          <button class="hover:text-white transition">Rekap Keluhan</button>
        </div>
      </div>
      <div class="flex items-center gap-4 text-white">
        <span class="text-sm">Pemerintah / Auditor</span>
        <button @click="router.push('/login')" class="p-1 hover:text-red-300 transition">
          <svg class="w-5 h-5" fill="none" stroke="currentColor" viewBox="0 0 24 24"><path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M17 16l4-4m0 0l-4-4m4 4H7m6 4v1a3 3 0 01-3 3H6a3 3 0 01-3-3V7a3 3 0 013-3h4a3 3 0 013 3v1"></path></svg>
        </button>
      </div>
    </nav>

    <main class="p-8 max-w-6xl mx-auto">
      <div class="bg-[#2a2a2a] rounded-xl border border-gray-700 shadow-xl overflow-hidden p-6">

        <div class="flex justify-between items-center mb-4">
          <h2 class="text-lg font-semibold text-gray-100 tracking-wide uppercase">Peta Sebaran Sekolah - Kota Surabaya</h2>
          <div class="flex gap-4 text-xs font-medium">
            <span class="flex items-center gap-2"><span class="w-3 h-3 rounded-full bg-emerald-500"></span> OTP Sukses</span>
            <span class="flex items-center gap-2"><span class="w-3 h-3 rounded-full bg-amber-400"></span> Di Jalan</span>
            <span class="flex items-center gap-2"><span class="w-3 h-3 rounded-full bg-red-500 animate-pulse"></span> Terkendala</span>
          </div>
        </div>

        <div id="map" class="w-full h-[400px] rounded-lg border border-gray-600 z-0 relative"></div>

        <div class="grid grid-cols-4 gap-4 mt-6">
          <div class="bg-[#1e1e1e] border border-gray-700 rounded-lg p-4 text-center">
            <p class="text-gray-400 text-xs font-medium uppercase mb-1">Sukses</p>
            <p class="text-3xl font-bold text-emerald-400">24</p>
          </div>
          <div class="bg-[#1e1e1e] border border-gray-700 rounded-lg p-4 text-center">
            <p class="text-gray-400 text-xs font-medium uppercase mb-1">Di Jalan</p>
            <p class="text-3xl font-bold text-amber-400">9</p>
          </div>
          <div class="bg-[#1e1e1e] border border-red-900/50 rounded-lg p-4 text-center">
            <p class="text-gray-400 text-xs font-medium uppercase mb-1">Kendala</p>
            <p class="text-3xl font-bold text-red-500">5</p>
          </div>
          <div class="bg-[#1e1e1e] border border-gray-700 rounded-lg p-4 text-center">
            <p class="text-gray-400 text-xs font-medium uppercase mb-1">Proses Masak</p>
            <p class="text-3xl font-bold text-blue-400">12</p>
          </div>
        </div>

      </div>
    </main>
  </div>
</template>

<style scoped>
#map {
  z-index: 10;
}
</style>