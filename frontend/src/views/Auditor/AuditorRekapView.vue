<script setup>
import { ref } from 'vue'
import { useRouter } from 'vue-router'
const router = useRouter()

const keluhanLog = ref([
  { waktu: '10:32', sekolah: 'SDN 12 Wonokromo', kategori: 'Keterlambatan', status: 'Belum Selesai' },
  { waktu: '09:15', sekolah: 'SDN 02 Rungkut', kategori: 'Kualitas Rasa', status: 'Sudah Selesai' },
  { waktu: '08:30', sekolah: 'SDN 03 Gayungan', kategori: 'Porsi Kurang', status: 'Sudah Selesai' }
])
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
          <button @click="router.push('/auditor/peta')" class="hover:text-white transition">Peta Kontrol</button>
          <button @click="router.push('/auditor/audit')" class="hover:text-white transition">Audit Keuangan</button>
          <button class="text-white border-b-2 border-white pb-1">Rekap Keluhan</button>
        </div>
      </div>
      <div class="flex items-center gap-4 text-white">
        <span class="text-sm">Pemerintah / Auditor</span>
        <button @click="router.push('/login')" class="p-1 hover:text-red-300 transition">
          <svg class="w-5 h-5" fill="none" stroke="currentColor" viewBox="0 0 24 24"><path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M17 16l4-4m0 0l-4-4m4 4H7m6 4v1a3 3 0 01-3 3H6a3 3 0 01-3-3V7a3 3 0 013-3h4a3 3 0 013 3v1"></path></svg>
        </button>
      </div>
    </nav>

    <main class="p-8 max-w-6xl mx-auto space-y-6">
      <div class="grid grid-cols-1 md:grid-cols-3 gap-6">
        <div class="bg-[#2a2a2a] p-6 rounded-xl border border-gray-700 shadow-sm">
          <h3 class="text-xs font-medium text-gray-400 uppercase tracking-wider mb-2">Total Keluhan</h3>
          <span class="text-4xl font-bold text-gray-100">24</span>
        </div>
        <div class="bg-[#2a2a2a] p-6 rounded-xl border border-gray-700 shadow-sm">
          <h3 class="text-xs font-medium text-gray-400 uppercase tracking-wider mb-2">Rata-Rata Rating</h3>
          <span class="text-4xl font-bold text-emerald-400">9.5<span class="text-xl text-gray-500">/10</span></span>
        </div>
        <div class="bg-[#2a2a2a] p-6 rounded-xl border border-gray-700 shadow-sm">
          <h3 class="text-xs font-medium text-gray-400 uppercase tracking-wider mb-2">Keluhan Terselesaikan</h3>
          <span class="text-4xl font-bold text-blue-400">19</span>
        </div>
      </div>

      <div class="bg-[#2a2a2a] rounded-xl border border-gray-700 shadow-xl overflow-hidden mt-8">
        <div class="p-6 border-b border-gray-700">
          <h2 class="text-lg font-semibold text-gray-100 tracking-wide uppercase">Log Keluhan Terbaru</h2>
        </div>
        <div class="overflow-x-auto">
          <table class="w-full text-left border-collapse">
            <thead>
            <tr class="bg-[#1e1e1e] text-gray-400 text-xs uppercase tracking-wider border-b border-gray-700">
              <th class="p-4 font-medium">Waktu</th>
              <th class="p-4 font-medium">Sekolah</th>
              <th class="p-4 font-medium">Kategori</th>
              <th class="p-4 font-medium">Status</th>
            </tr>
            </thead>
            <tbody class="text-sm">
            <tr v-for="(log, idx) in keluhanLog" :key="idx" class="border-b border-gray-700 hover:bg-[#333333] transition-colors">
              <td class="p-4 text-gray-400 font-mono">{{ log.waktu }}</td>
              <td class="p-4 text-gray-200 font-medium">{{ log.sekolah }}</td>
              <td class="p-4 text-gray-400">{{ log.kategori }}</td>
              <td class="p-4">
                  <span class="px-3 py-1 rounded-full text-xs font-bold border"
                        :class="log.status === 'Belum Selesai' ? 'bg-red-900/40 text-red-400 border-red-800' : 'bg-emerald-900/40 text-emerald-400 border-emerald-800'">
                    {{ log.status }}
                  </span>
              </td>
            </tr>
            </tbody>
          </table>
        </div>
      </div>
    </main>
  </div>
</template>

