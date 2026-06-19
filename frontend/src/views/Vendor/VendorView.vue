<script setup>
import { ref } from 'vue'
import { useRouter } from 'vue-router'
import { useAuthStore } from '../../store/auth'

const router = useRouter()
const authStore = useAuthStore()

const manifesPengiriman = ref([
  { sekolah: 'SDN 01 Surabaya', vendor: 'Dapur Barokah', kurir: 'Rudi H.', status: 'SUKSES', sisaWaktu: '' },
  { sekolah: 'SDN 02 Rungkut', vendor: 'Dapur Barokah', kurir: 'Agus M.', status: 'DI JALAN', sisaWaktu: '00:45:00' },
  { sekolah: 'SDN 03 Ketabang', vendor: 'Dapur Barokah', kurir: 'Dewi K.', status: 'DI JALAN', sisaWaktu: '01:15:00' },
  { sekolah: 'SDN 04 Gubeng', vendor: 'Dapur Barokah', kurir: 'David H.', status: 'PROSES MASAK', sisaWaktu: '02:30:00' }
])

const handleLogout = () => {
  authStore.logout()
  router.push('/login')
}
</script>

<template>
  <div class="min-h-screen bg-[#1e1e1e] text-gray-200 font-sans">
    <nav class="bg-blue-600 px-6 py-3 flex justify-between items-center shadow-md">
      <div class="flex items-center gap-6">
        <span class="text-lg font-bold text-white flex items-center gap-2">
          <div class="w-6 h-6 bg-white rounded flex items-center justify-center text-blue-600 text-xs">AG</div>
          AmanahGizi Vendor
        </span>
        <div class="hidden md:flex gap-4 text-sm font-medium text-blue-100">
          <button class="text-white border-b-2 border-white pb-1">Dashboard Dapur</button>
          <button @click="router.push('/vendor/uji-gizi')" class="hover:text-white transition">Uji Gizi AI</button>
          <button @click="router.push('/vendor/logistik')" class="hover:text-white transition">Logistik Lokal</button>
          <button class="hover:text-white transition">Manajemen Armada</button>
        </div>
      </div>
      <div class="flex items-center gap-6 text-white">
        <div class="flex items-center gap-2 bg-blue-800 px-3 py-1 rounded text-sm font-mono">
          <svg class="w-4 h-4" fill="none" stroke="currentColor" viewBox="0 0 24 24"><path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M12 8v4l3 3m6-3a9 9 0 11-18 0 9 9 0 0118 0z"></path></svg>
          01:30:15
        </div>
        <div class="flex items-center gap-4">
          <span class="text-sm">Dapur Barokah</span>
          <button @click="handleLogout" class="p-1 hover:text-red-300 transition">
            <svg class="w-5 h-5" fill="none" stroke="currentColor" viewBox="0 0 24 24"><path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M17 16l4-4m0 0l-4-4m4 4H7m6 4v1a3 3 0 01-3 3H6a3 3 0 01-3-3V7a3 3 0 013-3h4a3 3 0 013 3v1"></path></svg>
          </button>
        </div>
      </div>
    </nav>

    <main class="p-8 max-w-6xl mx-auto space-y-6">

      <div class="grid grid-cols-1 md:grid-cols-4 gap-6">
        <div class="bg-[#2a2a2a] p-6 rounded-xl border border-gray-700 shadow-sm flex flex-col justify-between">
          <h3 class="text-xs font-medium text-gray-400 uppercase tracking-wider mb-2">Target Porsi Harian</h3>
          <span class="text-4xl font-bold text-gray-100">420</span>
        </div>
        <div class="bg-[#2a2a2a] p-6 rounded-xl border border-gray-700 shadow-sm flex flex-col justify-between">
          <h3 class="text-xs font-medium text-gray-400 uppercase tracking-wider mb-2">Siap Kirim (Lolos AI)</h3>
          <span class="text-4xl font-bold text-emerald-400">280</span>
        </div>
        <div class="bg-[#2a2a2a] p-6 rounded-xl border border-gray-700 shadow-sm flex flex-col justify-between">
          <h3 class="text-xs font-medium text-gray-400 uppercase tracking-wider mb-2">Di Perjalanan</h3>
          <span class="text-4xl font-bold text-amber-400">140</span>
        </div>
        <div class="bg-[#2a2a2a] p-6 rounded-xl border border-gray-700 shadow-sm flex flex-col justify-between">
          <h3 class="text-xs font-medium text-gray-400 uppercase tracking-wider mb-2">Sukses Diterima</h3>
          <span class="text-4xl font-bold text-blue-400">0</span>
        </div>
      </div>

      <div class="bg-[#2a2a2a] rounded-xl border border-gray-700 shadow-xl overflow-hidden mt-8">
        <div class="p-6 border-b border-gray-700">
          <h2 class="text-lg font-semibold text-gray-100 tracking-wide uppercase">Manifes Pengiriman Hari Ini</h2>
        </div>

        <div class="overflow-x-auto">
          <table class="w-full text-left border-collapse">
            <thead>
            <tr class="bg-[#1e1e1e] text-gray-400 text-xs uppercase tracking-wider border-b border-gray-700">
              <th class="p-4 font-medium">Sekolah Tujuan</th>
              <th class="p-4 font-medium">Vendor</th>
              <th class="p-4 font-medium">Kurir</th>
              <th class="p-4 font-medium">Status</th>
              <th class="p-4 font-medium">Sisa Waktu</th>
            </tr>
            </thead>
            <tbody class="text-sm">
            <tr v-for="(item, index) in manifesPengiriman" :key="index" class="border-b border-gray-700 hover:bg-[#333333] transition-colors">
              <td class="p-4 text-gray-200 font-medium">{{ item.sekolah }}</td>
              <td class="p-4 text-gray-400">{{ item.vendor }}</td>
              <td class="p-4 text-gray-400">{{ item.kurir }}</td>
              <td class="p-4">
                  <span
                      class="px-3 py-1 rounded-full text-xs font-bold border"
                      :class="{
                      'bg-emerald-900/40 text-emerald-400 border-emerald-800': item.status === 'SUKSES',
                      'bg-amber-900/40 text-amber-400 border-amber-800': item.status === 'DI JALAN',
                      'bg-blue-900/40 text-blue-400 border-blue-800': item.status === 'PROSES MASAK'
                    }"
                  >
                    {{ item.status }}
                  </span>
              </td>
              <td class="p-4 text-gray-400 font-mono">{{ item.sisaWaktu || '-' }}</td>
            </tr>
            </tbody>
          </table>
        </div>
      </div>

    </main>
  </div>
</template>