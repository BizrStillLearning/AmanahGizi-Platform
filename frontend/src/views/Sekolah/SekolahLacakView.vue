<script setup>
import { onMounted } from 'vue'
import { useRouter } from 'vue-router'
import L from 'leaflet'
import 'leaflet/dist/leaflet.css'

const router = useRouter()

onMounted(() => {
  const map = L.map('map-lacak', { zoomControl: false }).setView([-7.260, 112.748], 15)
  L.tileLayer('https://{s}.basemaps.cartocdn.com/light_all/{z}/{x}/{y}{r}.png', { maxZoom: 19 }).addTo(map)

  const dapurLatLng = [-7.255, 112.745]
  const sekolahLatLng = [-7.265, 112.750]

  L.polyline([dapurLatLng, sekolahLatLng], { color: '#10b981', weight: 4, dashArray: '8, 8' }).addTo(map)

  const createMarker = (color) => L.divIcon({
    className: 'bg-transparent',
    html: `<div class="w-4 h-4 rounded-full border-2 border-white shadow-md ${color}"></div>`,
    iconSize: [16, 16]
  })

  L.marker(dapurLatLng, { icon: createMarker('bg-blue-500') }).addTo(map).bindTooltip('Dapur Vendor')
  L.marker(sekolahLatLng, { icon: createMarker('bg-emerald-500') }).addTo(map).bindTooltip('SDN 1 Surabaya', { permanent: true })
})
</script>

<template>
  <div class="min-h-screen bg-gray-50 flex flex-col max-w-[420px] mx-auto shadow-2xl relative font-sans">

    <header class="bg-white border-b border-gray-200 px-5 py-4 flex justify-between items-center sticky top-0 z-50">
      <h1 class="text-lg font-bold text-gray-800 tracking-tight">SDN 1 Surabaya</h1>
      <span class="px-2 py-1 bg-amber-100 text-amber-700 text-[10px] font-bold rounded animate-pulse">KURIR DI JALAN</span>
    </header>

    <main class="flex-1 relative z-0">
      <div id="map-lacak" class="w-full h-full absolute inset-0 z-0"></div>

      <div class="absolute top-4 left-4 right-4 z-10 bg-white/90 backdrop-blur-sm p-4 rounded-xl shadow-lg border border-gray-100">
        <div class="flex items-center gap-3">
          <div class="w-10 h-10 bg-emerald-100 rounded-full flex items-center justify-center text-emerald-600">
            <svg class="w-6 h-6" fill="none" stroke="currentColor" viewBox="0 0 24 24"><path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M16 7a4 4 0 11-8 0 4 4 0 018 0zM12 14a7 7 0 00-7 7h14a7 7 0 00-7-7z"></path></svg>
          </div>
          <div>
            <p class="text-xs text-gray-500 font-medium">Nama Kurir</p>
            <p class="text-sm font-bold text-gray-800">Rudi Hartono</p>
          </div>
          <div class="ml-auto text-right">
            <p class="text-xs text-gray-500 font-medium">Estimasi Tiba</p>
            <p class="text-sm font-bold text-emerald-600">10:45 WIB</p>
          </div>
        </div>
      </div>
    </main>

    <nav class="bg-white border-t border-gray-200 fixed bottom-0 w-full max-w-[420px] flex justify-around items-center pb-safe pt-2 px-2 z-50 shadow-[0_-4px_6px_-1px_rgba(0,0,0,0.05)]">
      <button @click="router.push('/sekolah')" class="flex flex-col items-center p-2 text-gray-400 w-full hover:text-emerald-500">
        <svg class="w-6 h-6 mb-1" fill="none" stroke="currentColor" viewBox="0 0 24 24"><path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M3 12l2-2m0 0l7-7 7 7M5 10v10a1 1 0 001 1h3m10-11l2 2m-2-2v10a1 1 0 01-1 1h-3m-6 0a1 1 0 001-1v-4a1 1 0 011-1h2a1 1 0 011 1v4a1 1 0 001 1m-6 0h6"></path></svg>
        <span class="text-[10px] font-medium">Dashboard</span>
      </button>
      <button class="flex flex-col items-center p-2 text-emerald-600 w-full">
        <svg class="w-6 h-6 mb-1" fill="none" stroke="currentColor" viewBox="0 0 24 24"><path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M9 20l-5.447-2.724A1 1 0 013 16.382V5.618a1 1 0 011.447-.894L9 7m0 13l6-3m-6 3V7m6 10l4.553 2.276A1 1 0 0021 18.382V7.618a1 1 0 00-.553-.894L15 4m0 13V4m0 0L9 7"></path></svg>
        <span class="text-[10px] font-bold">Lacak Kurir</span>
      </button>
      <button @click="router.push('/sekolah/evaluasi')" class="flex flex-col items-center p-2 text-gray-400 w-full hover:text-emerald-500">
        <svg class="w-6 h-6 mb-1" fill="none" stroke="currentColor" viewBox="0 0 24 24"><path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M11 5H6a2 2 0 00-2 2v11a2 2 0 002 2h11a2 2 0 002-2v-5m-1.414-9.414a2 2 0 112.828 2.828L11.828 15H9v-2.828l8.586-8.586z"></path></svg>
        <span class="text-[10px] font-medium">Evaluasi</span>
      </button>
    </nav>
  </div>
</template>

<style scoped>
.pb-safe {
  padding-bottom: env(safe-area-inset-bottom, 16px);
}
</style>